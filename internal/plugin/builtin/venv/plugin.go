package venv

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/plugin"
)

type venvPlugin struct{}

func New() plugin.Plugin { return &venvPlugin{} }

func (v *venvPlugin) Name() string { return "venv" }
func (v *venvPlugin) Hooks() []plugin.Hook {
	return []plugin.Hook{plugin.HookAfterSync, plugin.HookAfterClean}
}

func (v *venvPlugin) Execute(ctx *plugin.HookContext) error {
	switch ctx.Hook {
	case plugin.HookAfterSync:
		return v.afterSync(ctx)
	case plugin.HookAfterClean:
		return v.afterClean(ctx)
	}
	return nil
}

func (v *venvPlugin) afterSync(ctx *plugin.HookContext) error {
	log := ctx.Logger
	if log == nil {
		log = slog.Default()
	}

	p := ctx.Project
	venvName := optString(p.Options, "venv_name", "venv")
	venvPath := filepath.Join(p.Path, venvName)
	requiredVersion := optString(p.Options, "venv_version", "")

	pythonBin, mismatch, err := findPython(requiredVersion)
	if err != nil {
		return fmt.Errorf("venv: %w", err)
	}

	// shouldRecreate is set when an overwrite decision has been made and the
	// existing venv must be deleted before recreation.
	shouldRecreate := false

	if mismatch != "" {
		skip, err := resolveConflict(ctx, p.Path, mismatch, log)
		if err != nil {
			return err
		}
		if skip {
			return nil
		}
		shouldRecreate = true
	}

	// If the venv already exists and we haven't already decided to recreate it,
	// check whether its python matches the required version.
	if !shouldRecreate && requiredVersion != "" {
		if venvMismatch := venvVersionMismatch(venvPath, requiredVersion); venvMismatch != "" {
			skip, err := resolveConflict(ctx, p.Path, venvMismatch, log)
			if err != nil {
				return err
			}
			if skip {
				return nil
			}
			shouldRecreate = true
		}
	}

	if shouldRecreate {
		if _, statErr := os.Stat(venvPath); statErr == nil {
			if ctx.DryRun {
				log.Info("dry-run: would remove and recreate venv", "path", venvPath)
				return nil
			}
			// If pythonBin lives inside the venv we are about to delete (activated
			// venv in shell), find the next python3 in PATH first.
			if isUnder(pythonBin, venvPath) {
				pythonBin, err = lookPathExcluding("python3", venvPath)
				if err != nil {
					return fmt.Errorf("venv: no system python3 found outside venv: %w", err)
				}
			}
			log.Info("removing venv for recreation", "path", venvPath)
			if err := os.RemoveAll(venvPath); err != nil {
				return fmt.Errorf("venv: removing existing venv: %w", err)
			}
		}
	}

	if _, err := os.Stat(venvPath); os.IsNotExist(err) {
		if ctx.DryRun {
			log.Info("dry-run: would create venv", "path", venvPath)
			return nil
		}
		log.Info("creating venv", "path", venvPath)
		cmd := exec.CommandContext(ctx.Ctx, pythonBin, "-m", "venv", venvPath)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("venv: creating venv: %s: %w", string(out), err)
		}
	}

	req := filepath.Join(p.Path, "requirements.txt")
	if _, err := os.Stat(req); err == nil {
		pip := filepath.Join(venvPath, "bin", "pip")
		if ctx.DryRun {
			log.Info("dry-run: would install requirements", "file", req)
			return nil
		}
		log.Info("installing requirements", "file", req)
		cmd := exec.CommandContext(ctx.Ctx, pip, "install", "-r", req)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("venv: pip install: %s: %w", string(out), err)
		}
	}
	return nil
}

// resolveConflict calls the resolver and returns (skip=true, nil) for Skip,
// (false, nil) for Overwrite, or (false, err) for nil resolver or Resolve error.
func resolveConflict(ctx *plugin.HookContext, projectPath, mismatch string, log *slog.Logger) (skip bool, err error) {
	if ctx.Resolver == nil {
		return false, fmt.Errorf("venv: version mismatch: %s", mismatch)
	}
	decision, err := ctx.Resolver.Resolve(ctx.Ctx, conflict.Conflict{
		Path:    projectPath,
		Kind:    "venv_version",
		Message: mismatch,
	})
	if err != nil {
		return false, fmt.Errorf("venv: resolving version mismatch: %w", err)
	}
	if decision == conflict.DecisionSkip {
		log.Info("skipping venv: python version mismatch", "detail", mismatch)
		return true, nil
	}
	return false, nil
}

// venvVersionMismatch returns a non-empty description if the venv at venvPath
// exists and its python doesn't match requiredVersion. Returns "" if the venv
// doesn't exist, can't be queried, or the version matches.
func venvVersionMismatch(venvPath, requiredVersion string) string {
	for _, name := range []string{"python3", "python"} {
		p := filepath.Join(venvPath, "bin", name)
		out, err := exec.Command(p, "--version").Output()
		if err != nil {
			continue
		}
		installed := strings.TrimSpace(string(out))
		if !strings.HasPrefix(installed, "Python "+requiredVersion) {
			return fmt.Sprintf("need %s, got %s", requiredVersion, installed)
		}
		return ""
	}
	return ""
}

func (v *venvPlugin) afterClean(ctx *plugin.HookContext) error {
	log := ctx.Logger
	if log == nil {
		log = slog.Default()
	}

	if !optBool(ctx.Project.Options, "venv_clean", false) {
		return nil
	}
	venvName := optString(ctx.Project.Options, "venv_name", "venv")
	venvPath := filepath.Join(ctx.Project.Path, venvName)
	if _, err := os.Stat(venvPath); os.IsNotExist(err) {
		return nil
	}
	if ctx.DryRun {
		log.Info("dry-run: would remove venv", "path", venvPath)
		return nil
	}
	log.Info("removing venv", "path", venvPath)
	return os.RemoveAll(venvPath)
}

// findPython returns (bin, mismatch, err).
// mismatch is non-empty when the installed version doesn't satisfy requiredVersion.
// err is non-nil only for hard failures (python3 not found, can't run it).
//
// When requiredVersion is set, the version-specific binary is tried first
// (e.g. python3.14 for "3.14") before falling back to the generic python3.
func findPython(requiredVersion string) (bin, mismatch string, err error) {
	if requiredVersion != "" {
		if specific, ok := findVersionedPython(requiredVersion); ok {
			return specific, "", nil
		}
	}

	bin, err = exec.LookPath("python3")
	if err != nil {
		return "", "", fmt.Errorf("python3 not found on PATH")
	}
	if requiredVersion == "" {
		return bin, "", nil
	}
	out, err := exec.Command(bin, "--version").Output()
	if err != nil {
		return "", "", fmt.Errorf("checking python version: %w", err)
	}
	installed := strings.TrimSpace(string(out))
	if !strings.HasPrefix(installed, "Python "+requiredVersion) {
		return bin, fmt.Sprintf("need %s, got %s", requiredVersion, installed), nil
	}
	return bin, "", nil
}

// findVersionedPython looks for a binary like "python3.14" derived from version
// (e.g. "3.14" or "3.14.3"), verifies it reports a version matching the prefix,
// and returns it. Returns ("", false) if the binary is not found or doesn't match.
func findVersionedPython(version string) (string, bool) {
	parts := strings.SplitN(version, ".", 3)
	if len(parts) < 2 {
		return "", false
	}
	name := "python" + parts[0] + "." + parts[1] // e.g. "python3.14"
	p, err := exec.LookPath(name)
	if err != nil {
		return "", false
	}
	out, err := exec.Command(p, "--version").Output()
	if err != nil {
		return "", false
	}
	if strings.HasPrefix(strings.TrimSpace(string(out)), "Python "+version) {
		return p, true
	}
	return "", false
}

// lookPathExcluding finds `file` in PATH, skipping entries that are under excludeDir.
func lookPathExcluding(file, excludeDir string) (string, error) {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if isUnder(dir, excludeDir) {
			continue
		}
		full := filepath.Join(dir, file)
		if fi, err := os.Stat(full); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return full, nil
		}
	}
	return "", fmt.Errorf("%s not found on PATH outside %s", file, excludeDir)
}

// isUnder reports whether path is inside (or equal to) parent.
func isUnder(path, parent string) bool {
	return path == parent || strings.HasPrefix(path, parent+string(os.PathSeparator))
}

func optString(opts map[string]any, key, def string) string {
	if v, ok := opts[key]; ok {
		switch s := v.(type) {
		case string:
			return s
		case int:
			return fmt.Sprintf("%d", s)
		case float64:
			return fmt.Sprintf("%g", s)
		}
	}
	return def
}

func optBool(opts map[string]any, key string, def bool) bool {
	if v, ok := opts[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}
