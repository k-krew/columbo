package scoring

import (
	corev1 "k8s.io/api/core/v1"
)

// Result holds the suspicion score and the human-readable reasons that
// contributed to it for a single pod.
type Result struct {
	Pod     corev1.Pod
	Score   int
	Reasons []string
}

// Input carries everything the scorer needs beyond the pod itself.
type Input struct {
	Services []corev1.Service
	Weights  Weights
	// servicesByNS is built lazily on first use via IndexServices.
	servicesByNS map[string][]corev1.Service
}

// IndexServices pre-indexes the service list by namespace so that per-pod
// service lookups are O(services-in-namespace) instead of O(all-services).
// Call this once before scoring a batch of pods.
func (in *Input) IndexServices() {
	in.servicesByNS = make(map[string][]corev1.Service, len(in.Services))
	for _, svc := range in.Services {
		in.servicesByNS[svc.Namespace] = append(in.servicesByNS[svc.Namespace], svc)
	}
}

// AboveThreshold returns only the results whose score meets or exceeds the
// given threshold.
func AboveThreshold(results []Result, threshold int) []Result {
	var out []Result
	for _, r := range results {
		if r.Score >= threshold {
			out = append(out, r)
		}
	}
	return out
}

// Score evaluates a single pod against all scoring rules and returns a Result.
// Bare pods (no ownerReferences) receive the no-owner signal; pods with owners
// skip that signal but are still scored on every other rule.
func Score(pod corev1.Pod, in Input) Result {
	r := Result{Pod: pod}
	w := in.Weights
	nsServices := in.servicesByNS[pod.Namespace]

	r.add(scoreNoOwnerRefs(pod, w.NoOwnerRefs))
	r.add(scoreNoServiceMatch(pod, nsServices, w.NoServiceMatch))
	r.add(scoreNoLabels(pod, w.NoLabels))
	r.add(scoreSuspiciousNamespace(pod, w.SuspiciousNamespace))
	r.add(scorePhase(pod, w.TerminalPhase))
	r.add(scoreCrashLoopBackOff(pod, w.CrashLoopBackOff))
	r.add(scoreNoResources(pod, w.NoResources))
	r.add(scoreDebugName(pod, w.DebugName))
	r.add(scoreDefaultServiceAccount(pod, w.DefaultServiceAccount))
	r.add(scoreLatestImageTag(pod, w.LatestImageTag))

	return r
}

func (r *Result) add(points int, reason string) {
	if points > 0 {
		r.Score += points
		r.Reasons = append(r.Reasons, reason)
	}
}
