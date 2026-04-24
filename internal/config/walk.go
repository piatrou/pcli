package config

import (
	"path/filepath"

	"github.com/piatrou/pcli/internal/project"
)

// Walk flattens the recursive project tree into a slice of ResolvedProjects.
func Walk(cfg *Config, workdir string) ([]*project.ResolvedProject, error) {
	var result []*project.ResolvedProject
	for name, node := range cfg.Projects {
		walkNode(name, filepath.Join(workdir, name), node, cfg.Global, &result)
	}
	return result, nil
}

func walkNode(name, path string, node *ProjectNode, global Global, out *[]*project.ResolvedProject) {
	if node == nil {
		return
	}
	switch node.Kind {
	case KindDirectory:
		for childName, child := range node.DirSpec {
			walkNode(
				name+"/"+childName,
				filepath.Join(path, childName),
				child, global, out,
			)
		}
	case KindProject:
		*out = append(*out, resolve(name, path, node.ProjSpec, global))
	}
}
