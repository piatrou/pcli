package conflict

type Decision int

const (
	DecisionSkip      Decision = iota
	DecisionOverwrite
	DecisionAbort
)
