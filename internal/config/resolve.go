package config

import "github.com/piatrou/pcli/internal/project"

func resolve(name, path string, spec *ProjectParameters, global Global) *project.ResolvedProject {
	rp := &project.ResolvedProject{
		Name:    name,
		Path:    path,
		Options: make(map[string]any),
	}

	if global.Project != nil {
		rp.Repository = global.Project.Repository
		rp.Plugins = appendUnique(rp.Plugins, global.Project.Plugins)
		rp.TmpPatterns = append(rp.TmpPatterns, global.Project.Tmp...)
		for k, v := range global.Project.Options {
			rp.Options[k] = v
		}
	}
	rp.TmpPatterns = append(global.Tmp, rp.TmpPatterns...)

	if spec != nil {
		if spec.Repository != "" {
			rp.Repository = spec.Repository
		}
		rp.Plugins = appendUnique(rp.Plugins, spec.Plugins)
		rp.TmpPatterns = append(rp.TmpPatterns, spec.Tmp...)
		for k, v := range spec.Options {
			rp.Options[k] = v
		}
	}

	return rp
}

func appendUnique(base, extra []string) []string {
	seen := make(map[string]bool, len(base))
	for _, s := range base {
		seen[s] = true
	}
	result := make([]string, len(base), len(base)+len(extra))
	copy(result, base)
	for _, s := range extra {
		if !seen[s] {
			result = append(result, s)
			seen[s] = true
		}
	}
	return result
}
