package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Global   Global                  `yaml:"global"`
	Projects map[string]*ProjectNode `yaml:"projects"`
}

type Global struct {
	Workdir string             `yaml:"workdir"`
	Project *ProjectParameters `yaml:"project"`
	Plugins []string           `yaml:"plugins"`
	Tmp     []string           `yaml:"tmp"`
	Options map[string]any     `yaml:"options"`
}

type ProjectKind string

const (
	KindProject   ProjectKind = "project"
	KindDirectory ProjectKind = "directory"
)

// ProjectNode is the union type for a config entry: either a leaf project or a
// directory containing nested ProjectNodes.
type ProjectNode struct {
	Kind     ProjectKind
	ProjSpec *ProjectParameters      // non-nil when Kind==KindProject and spec present
	DirSpec  map[string]*ProjectNode // non-nil when Kind==KindDirectory and spec present
}

func (n *ProjectNode) UnmarshalYAML(value *yaml.Node) error {
	var raw struct {
		Kind ProjectKind `yaml:"kind"`
		Spec yaml.Node   `yaml:"spec"`
	}
	if err := value.Decode(&raw); err != nil {
		return fmt.Errorf("decoding project node: %w", err)
	}
	n.Kind = raw.Kind
	if n.Kind == "" {
		n.Kind = KindProject
	}
	if n.Kind != KindProject && n.Kind != KindDirectory {
		return fmt.Errorf("unknown kind %q: must be %q or %q", n.Kind, KindProject, KindDirectory)
	}
	if raw.Spec.Kind == 0 { // spec absent
		return nil
	}
	switch n.Kind {
	case KindProject:
		n.ProjSpec = &ProjectParameters{}
		return raw.Spec.Decode(n.ProjSpec)
	case KindDirectory:
		n.DirSpec = make(map[string]*ProjectNode)
		return raw.Spec.Decode(&n.DirSpec)
	}
	return nil
}

func (n *ProjectNode) MarshalYAML() (interface{}, error) {
	raw := struct {
		Kind ProjectKind `yaml:"kind"`
		Spec interface{} `yaml:"spec,omitempty"`
	}{
		Kind: n.Kind,
	}
	switch n.Kind {
	case KindProject:
		raw.Spec = n.ProjSpec
	case KindDirectory:
		raw.Spec = n.DirSpec
	}
	return raw, nil
}

type ProjectParameters struct {
	Repository string         `yaml:"repository"`
	Plugins    []string       `yaml:"plugins"`
	Tmp        []string       `yaml:"tmp"`
	Options    map[string]any `yaml:"options"`
}
