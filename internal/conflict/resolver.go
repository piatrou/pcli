package conflict

import "context"

// Conflict describes a situation requiring user decision.
type Conflict struct {
	Path    string
	Kind    string
	Message string
}

// Resolver decides what to do when a conflict occurs.
type Resolver interface {
	Resolve(ctx context.Context, c Conflict) (Decision, error)
}
