package project

// ResolvedProject is a fully merged, ready-to-execute leaf project.
type ResolvedProject struct {
	Name        string
	Path        string
	Repository  string
	Plugins     []string
	TmpPatterns []string
	Options     map[string]any
}
