package config

import (
	"errors"
	"fmt"
	"strings"
)

func Validate(cfg *Config) error {
	var errs []string
	for name, node := range cfg.Projects {
		if err := validateNode(name, node); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New("config validation errors:\n  " + strings.Join(errs, "\n  "))
	}
	return nil
}

func validateNode(name string, node *ProjectNode) error {
	if node == nil {
		return fmt.Errorf("project %q: nil node (use `{}` for an empty project)", name)
	}
	if node.Kind == KindDirectory && node.DirSpec != nil {
		for childName, child := range node.DirSpec {
			if err := validateNode(name+"/"+childName, child); err != nil {
				return err
			}
		}
	}
	return nil
}
