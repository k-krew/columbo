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
// Bare pods (no ownerReferences) receive the +50 signal; pods with owners skip
// that signal but are still scored on every other rule.
func Score(pod corev1.Pod, in Input) Result {
	r := Result{Pod: pod}

	nsServices := in.servicesByNS[pod.Namespace]

	r.add(scoreNoOwnerRefs(pod))
	r.add(scoreNoServiceMatch(pod, nsServices))
	r.add(scoreNoLabels(pod))
	r.add(scoreSuspiciousNamespace(pod))
	r.add(scorePhase(pod))
	r.add(scoreCrashLoopBackOff(pod))
	r.add(scoreNoResources(pod))
	r.add(scoreDebugName(pod))
	r.add(scoreDefaultServiceAccount(pod))
	r.add(scoreLatestImageTag(pod))

	return r
}

func (r *Result) add(points int, reason string) {
	if points > 0 {
		r.Score += points
		r.Reasons = append(r.Reasons, reason)
	}
}
