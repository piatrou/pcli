package conflict

import (
	"context"
	"fmt"

	"github.com/AlecAivazis/survey/v2"
)

type InteractiveResolver struct{}

func NewInteractive() Resolver { return &InteractiveResolver{} }

func (r *InteractiveResolver) Resolve(_ context.Context, c Conflict) (Decision, error) {
	fmt.Printf("\nConflict at %s (%s)\n%s\n", c.Path, c.Kind, c.Message)
	var choice string
	prompt := &survey.Select{
		Message: "What should pcli do?",
		Options: []string{"skip", "overwrite", "abort"},
		Default: "skip",
	}
	if err := survey.AskOne(prompt, &choice); err != nil {
		return DecisionAbort, fmt.Errorf("reading user input: %w", err)
	}
	switch choice {
	case "overwrite":
		return DecisionOverwrite, nil
	case "abort":
		return DecisionAbort, nil
	default:
		return DecisionSkip, nil
	}
}
