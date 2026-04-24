package runner

import (
	"context"
	"fmt"

	"github.com/piatrou/pcli/internal/project"
)

// CheckProject returns true if the project has uncommitted changes.
// Local-only projects are always considered clean.
func CheckProject(_ context.Context, rc *RunContext, p *project.ResolvedProject) (bool, error) {
	if p.Repository == "" {
		return false, nil
	}
	dirty, err := rc.VCS.IsDirty(p.Path)
	if err != nil {
		return false, fmt.Errorf("checking %s: %w", p.Name, err)
	}
	return dirty, nil
}
