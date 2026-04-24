package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// InsertProject inserts a project at the given path within cfg.Projects.
// A single-element path inserts at the top level; longer paths traverse/create
// KindDirectory nodes for each intermediate segment.
func InsertProject(cfg *Config, path []string, params *ProjectParameters) error {
	if cfg.Projects == nil {
		cfg.Projects = make(map[string]*ProjectNode)
	}

	nodes := cfg.Projects
	for i, segment := range path {
		isLeaf := i == len(path)-1

		existing, exists := nodes[segment]
		if isLeaf {
			if exists {
				return fmt.Errorf("config: project %q already exists", segment)
			}
			nodes[segment] = &ProjectNode{Kind: KindProject, ProjSpec: params}
			return nil
		}

		// Intermediate segment: must be a directory node.
		if exists {
			if existing.Kind != KindDirectory {
				return fmt.Errorf("config: path segment %q is a project, not a directory", segment)
			}
			if existing.DirSpec == nil {
				existing.DirSpec = make(map[string]*ProjectNode)
			}
			nodes = existing.DirSpec
		} else {
			dir := &ProjectNode{Kind: KindDirectory, DirSpec: make(map[string]*ProjectNode)}
			nodes[segment] = dir
			nodes = dir.DirSpec
		}
	}
	return nil
}

// Write serializes cfg to YAML and writes it to path, creating or truncating the file.
func Write(cfg *Config, path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("config: marshalling: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("config: writing %s: %w", path, err)
	}
	return nil
}
