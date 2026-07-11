package scoring

import (
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

func scoreNoOwnerRefs(pod corev1.Pod, points int) (int, string) {
	if len(pod.OwnerReferences) == 0 {
		return points, fmt.Sprintf("no ownerReferences (+%d)", points)
	}
	return 0, ""
}

func scoreNoServiceMatch(pod corev1.Pod, services []corev1.Service, points int) (int, string) {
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
	return points, fmt.Sprintf("no Service match (+%d)", points)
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

func scoreNoLabels(pod corev1.Pod, points int) (int, string) {
	if len(pod.Labels) == 0 {
		return points, fmt.Sprintf("no labels (+%d)", points)
	}
	return 0, ""
}

func scoreSuspiciousNamespace(pod corev1.Pod, points int) (int, string) {
	ns := pod.Namespace
	if ns == "default" || ns == "test" {
		return points, fmt.Sprintf("namespace=%s (+%d)", ns, points)
	}
	return 0, ""
}

func scorePhase(pod corev1.Pod, points int) (int, string) {
	phase := pod.Status.Phase
	if phase == corev1.PodFailed || phase == corev1.PodSucceeded {
		return points, fmt.Sprintf("phase=%s (+%d)", phase, points)
	}
	return 0, ""
}

func scoreCrashLoopBackOff(pod corev1.Pod, points int) (int, string) {
	allStatuses := append(pod.Status.ContainerStatuses, pod.Status.InitContainerStatuses...)
	for _, cs := range allStatuses {
		if cs.State.Waiting != nil && cs.State.Waiting.Reason == "CrashLoopBackOff" {
			return points, fmt.Sprintf("CrashLoopBackOff (+%d)", points)
		}
	}
	return 0, ""
}

// scoreNoResources awards points when every container (including init containers)
// has no meaningful CPU or memory constraint. An explicitly set quantity of
// zero (e.g. cpu: "0") is treated the same as absent — a zero limit is no
// constraint at all, so the signal still fires.
func scoreNoResources(pod corev1.Pod, points int) (int, string) {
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
	return points, fmt.Sprintf("no CPU/memory requests or limits (+%d)", points)
}

var debugSubstrings = []string{"debug", "test", "shell", "ubuntu", "busybox", "curl"}

func scoreDebugName(pod corev1.Pod, points int) (int, string) {
	lower := strings.ToLower(pod.Name)
	for _, sub := range debugSubstrings {
		if strings.Contains(lower, sub) {
			return points, fmt.Sprintf("debug-like name (%q) (+%d)", sub, points)
		}
	}
	return 0, ""
}

func scoreDefaultServiceAccount(pod corev1.Pod, points int) (int, string) {
	if pod.Spec.ServiceAccountName == "default" || pod.Spec.ServiceAccountName == "" {
		return points, fmt.Sprintf("serviceAccountName=default (+%d)", points)
	}
	return 0, ""
}

func scoreLatestImageTag(pod corev1.Pod, points int) (int, string) {
	allContainers := append(pod.Spec.Containers, pod.Spec.InitContainers...)
	for _, c := range allContainers {
		if hasLatestOrNoTag(c.Image) {
			return points, fmt.Sprintf("uses :latest or missing image tag (+%d)", points)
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
