package scoring

// Weights holds the point values for each scoring signal.
// A zero-value Weights is treated as "use defaults" by Score — call
// DefaultWeights to get the built-in values explicitly.
type Weights struct {
	NoOwnerRefs           int
	NoServiceMatch        int
	NoLabels              int
	SuspiciousNamespace   int
	TerminalPhase         int
	CrashLoopBackOff      int
	NoResources           int
	DebugName             int
	DefaultServiceAccount int
	LatestImageTag        int
}

// DefaultWeights returns the built-in point values for every scoring signal.
func DefaultWeights() Weights {
	return Weights{
		NoOwnerRefs:           50,
		NoServiceMatch:        10,
		NoLabels:              10,
		SuspiciousNamespace:   5,
		TerminalPhase:         20,
		CrashLoopBackOff:      15,
		NoResources:           10,
		DebugName:             15,
		DefaultServiceAccount: 5,
		LatestImageTag:        10,
	}
}
