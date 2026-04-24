package conflict

import "golang.org/x/term"

// Select returns the appropriate Resolver based on flags and whether stdout is a TTY.
func Select(alwaysSkip, alwaysOverwrite bool) Resolver {
	if alwaysSkip {
		return AlwaysSkip()
	}
	if alwaysOverwrite {
		return AlwaysOverwrite()
	}
	if term.IsTerminal(1) {
		return NewInteractive()
	}
	return AlwaysAbort()
}
