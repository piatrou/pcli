package plugin

import "github.com/piatrou/pcli/internal/project"

// Registry maps plugin names to Plugin implementations.
type Registry struct {
	builtins map[string]Plugin
}

func NewRegistry() *Registry {
	return &Registry{builtins: make(map[string]Plugin)}
}

func (r *Registry) Register(p Plugin) {
	if _, exists := r.builtins[p.Name()]; exists {
		panic("duplicate plugin name: " + p.Name())
	}
	r.builtins[p.Name()] = p
}

// Resolve returns the ordered list of built-in plugins applicable to proj,
// after applying include (additions) and exclude (removals).
// Unknown names are silently skipped — the Dispatcher handles exec lookup.
func (r *Registry) Resolve(proj *project.ResolvedProject, include, exclude []string) ([]Plugin, error) {
	excl := make(map[string]bool, len(exclude))
	for _, e := range exclude {
		excl[e] = true
	}

	names := appendUnique(proj.Plugins, include)

	var result []Plugin
	for _, name := range names {
		if excl[name] {
			continue
		}
		if p, ok := r.builtins[name]; ok {
			result = append(result, p)
		}
	}
	return result, nil
}

func (r *Registry) AllPlugins() []Plugin {
	result := make([]Plugin, 0, len(r.builtins))
	for _, p := range r.builtins {
		result = append(result, p)
	}
	return result
}

func appendUnique(base, extra []string) []string {
	seen := make(map[string]bool, len(base))
	result := make([]string, 0, len(base)+len(extra))
	for _, s := range base {
		if !seen[s] {
			result = append(result, s)
			seen[s] = true
		}
	}
	for _, s := range extra {
		if !seen[s] {
			result = append(result, s)
			seen[s] = true
		}
	}
	return result
}
