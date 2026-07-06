package scoring

import (
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

func scoreNoOwnerRefs(pod corev1.Pod) (int, string) {
	if len(pod.OwnerReferences) == 0 {
		return 50, "no ownerReferences (+50)"
	}
	return 0, ""
}

func scoreNoServiceMatch(pod corev1.Pod, services []corev1.Service) (int, string) {
	for _, svc := range services {
		if svc.Namespace != pod.Namespace {
			continue
		}
		if len(svc.Spec.Selector) == 0 {
			continue
		}
		if labelsMatchSelector(pod.Labels, svc.Spec.Selector) {
			return 0, ""
		}
	}
	return 10, "no Service match (+10)"
}

// labelsMatchSelector returns true when every key-value pair in selector is
// present in labels (standard Kubernetes label-selector semantics).
func labelsMatchSelector(labels, selector map[string]string) bool {
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

func scoreNoLabels(pod corev1.Pod) (int, string) {
	if len(pod.Labels) == 0 {
		return 10, "no labels (+10)"
	}
	return 0, ""
}

func scoreSuspiciousNamespace(pod corev1.Pod) (int, string) {
	ns := pod.Namespace
	if ns == "default" || ns == "test" {
		return 5, fmt.Sprintf("namespace=%s (+5)", ns)
	}
	return 0, ""
}

func scorePhase(pod corev1.Pod) (int, string) {
	phase := pod.Status.Phase
	if phase == corev1.PodFailed || phase == corev1.PodSucceeded {
		return 20, fmt.Sprintf("phase=%s (+20)", phase)
	}
	return 0, ""
}

func scoreCrashLoopBackOff(pod corev1.Pod) (int, string) {
	allStatuses := append(pod.Status.ContainerStatuses, pod.Status.InitContainerStatuses...)
	for _, cs := range allStatuses {
		if cs.State.Waiting != nil && cs.State.Waiting.Reason == "CrashLoopBackOff" {
			return 15, "CrashLoopBackOff (+15)"
		}
	}
	return 0, ""
}

// scoreNoResources awards +10 when every container (including init containers)
// has no meaningful CPU or memory constraint. An explicitly set quantity of
// zero (e.g. cpu: "0") is treated the same as absent — a zero limit is no
// constraint at all, so the signal still fires.
func scoreNoResources(pod corev1.Pod) (int, string) {
	allContainers := append(pod.Spec.Containers, pod.Spec.InitContainers...)
	for _, c := range allContainers {
		r := c.Resources
		if r.Requests.Cpu().Value() > 0 ||
			!r.Requests.Memory().IsZero() ||
			r.Limits.Cpu().Value() > 0 ||
			!r.Limits.Memory().IsZero() {
			return 0, ""
		}
	}
	return 10, "no CPU/memory requests or limits (+10)"
}

var debugSubstrings = []string{"debug", "test", "shell", "ubuntu", "busybox", "curl"}

func scoreDebugName(pod corev1.Pod) (int, string) {
	lower := strings.ToLower(pod.Name)
	for _, sub := range debugSubstrings {
		if strings.Contains(lower, sub) {
			return 15, fmt.Sprintf("debug-like name (%q) (+15)", sub)
		}
	}
	return 0, ""
}

func scoreDefaultServiceAccount(pod corev1.Pod) (int, string) {
	if pod.Spec.ServiceAccountName == "default" || pod.Spec.ServiceAccountName == "" {
		return 5, "serviceAccountName=default (+5)"
	}
	return 0, ""
}

func scoreLatestImageTag(pod corev1.Pod) (int, string) {
	allContainers := append(pod.Spec.Containers, pod.Spec.InitContainers...)
	for _, c := range allContainers {
		if hasLatestOrNoTag(c.Image) {
			return 10, "uses :latest or missing image tag (+10)"
		}
	}
	return 0, ""
}

// hasLatestOrNoTag returns true when the image reference uses the :latest tag
// or omits a tag entirely (which Docker resolves to :latest at pull time).
// Registry host:port prefixes (e.g. registry.io:5000/image) are handled by
// examining only the final path component for the colon separator.
func hasLatestOrNoTag(image string) bool {
	if image == "" {
		return false
	}
	lastSlash := strings.LastIndex(image, "/")
	nameAndTag := image[lastSlash+1:]
	colon := strings.LastIndex(nameAndTag, ":")
	if colon == -1 {
		return true
	}
	tag := nameAndTag[colon+1:]
	return tag == "latest" || tag == ""
}
