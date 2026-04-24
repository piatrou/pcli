package conflict

import "context"

type PolicyResolver struct {
	decision Decision
}

func AlwaysSkip() Resolver      { return &PolicyResolver{decision: DecisionSkip} }
func AlwaysOverwrite() Resolver { return &PolicyResolver{decision: DecisionOverwrite} }
func AlwaysAbort() Resolver     { return &PolicyResolver{decision: DecisionAbort} }

func (p *PolicyResolver) Resolve(_ context.Context, _ Conflict) (Decision, error) {
	return p.decision, nil
}
