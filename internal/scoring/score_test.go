package scoring

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// --- scoreNoOwnerRefs ---

func TestScoreNoOwnerRefs_NoOwners(t *testing.T) {
	pod := corev1.Pod{}
	pts, reason := scoreNoOwnerRefs(pod, 50)
	if pts != 50 {
		t.Errorf("expected 50, got %d", pts)
	}
	if reason == "" {
		t.Error("expected a reason string")
	}
}

func TestScoreNoOwnerRefs_WithOwner(t *testing.T) {
	pod := corev1.Pod{}
	pod.OwnerReferences = []metav1.OwnerReference{{Kind: "ReplicaSet", Name: "rs-abc"}}
	pts, _ := scoreNoOwnerRefs(pod, 50)
	if pts != 0 {
		t.Errorf("expected 0, got %d", pts)
	}
}

// --- scoreNoServiceMatch ---

func TestScoreNoServiceMatch_NoServices(t *testing.T) {
	pod := corev1.Pod{}
	pod.Namespace = "default"
	pod.Labels = map[string]string{"app": "nginx"}
	pts, _ := scoreNoServiceMatch(pod, nil, 10)
	if pts != 10 {
		t.Errorf("expected 10 with no services, got %d", pts)
	}
}

func TestScoreNoServiceMatch_MatchingService(t *testing.T) {
	pod := corev1.Pod{}
	pod.Namespace = "default"
	pod.Labels = map[string]string{"app": "nginx"}

	svc := corev1.Service{}
	svc.Namespace = "default"
	svc.Spec.Selector = map[string]string{"app": "nginx"}

	pts, _ := scoreNoServiceMatch(pod, []corev1.Service{svc}, 10)
	if pts != 0 {
		t.Errorf("expected 0 when a service matches, got %d", pts)
	}
}

func TestScoreNoServiceMatch_ServiceInDifferentNamespace(t *testing.T) {
	pod := corev1.Pod{}
	pod.Namespace = "default"
	pod.Labels = map[string]string{"app": "nginx"}

	svc := corev1.Service{}
	svc.Namespace = "other"
	svc.Spec.Selector = map[string]string{"app": "nginx"}

	pts, _ := scoreNoServiceMatch(pod, []corev1.Service{svc}, 10)
	if pts != 10 {
		t.Errorf("expected 10 when service is in different namespace, got %d", pts)
	}
}

func TestScoreNoServiceMatch_ServiceWithEmptySelector(t *testing.T) {
	pod := corev1.Pod{}
	pod.Namespace = "default"
	pod.Labels = map[string]string{"app": "nginx"}

	svc := corev1.Service{}
	svc.Namespace = "default"
	svc.Spec.Selector = map[string]string{}

	pts, _ := scoreNoServiceMatch(pod, []corev1.Service{svc}, 10)
	if pts != 10 {
		t.Errorf("expected 10 when service has empty selector, got %d", pts)
	}
}

// --- scoreNoLabels ---

func TestScoreNoLabels_NoLabels(t *testing.T) {
	pts, _ := scoreNoLabels(corev1.Pod{}, 10)
	if pts != 10 {
		t.Errorf("expected 10, got %d", pts)
	}
}

func TestScoreNoLabels_WithLabels(t *testing.T) {
	pod := corev1.Pod{}
	pod.Labels = map[string]string{"app": "nginx"}
	pts, _ := scoreNoLabels(pod, 10)
	if pts != 0 {
		t.Errorf("expected 0, got %d", pts)
	}
}

// --- scoreSuspiciousNamespace ---

func TestScoreSuspiciousNamespace(t *testing.T) {
	cases := []struct {
		ns       string
		expected int
	}{
		{"default", 5},
		{"test", 5},
		{"production", 0},
		{"kube-system", 0},
	}
	for _, tc := range cases {
		pod := corev1.Pod{}
		pod.Namespace = tc.ns
		pts, _ := scoreSuspiciousNamespace(pod, 5)
		if pts != tc.expected {
			t.Errorf("namespace=%q: expected %d, got %d", tc.ns, tc.expected, pts)
		}
	}
}

// --- scorePhase ---

func TestScorePhase(t *testing.T) {
	cases := []struct {
		phase    corev1.PodPhase
		expected int
	}{
		{corev1.PodFailed, 20},
		{corev1.PodSucceeded, 20},
		{corev1.PodRunning, 0},
		{corev1.PodPending, 0},
	}
	for _, tc := range cases {
		pod := corev1.Pod{}
		pod.Status.Phase = tc.phase
		pts, _ := scorePhase(pod, 20)
		if pts != tc.expected {
			t.Errorf("phase=%q: expected %d, got %d", tc.phase, tc.expected, pts)
		}
	}
}

// --- scoreCrashLoopBackOff ---

func TestScoreCrashLoopBackOff_Detected(t *testing.T) {
	pod := corev1.Pod{}
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{
		{
			State: corev1.ContainerState{
				Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"},
			},
		},
	}
	pts, _ := scoreCrashLoopBackOff(pod, 15)
	if pts != 15 {
		t.Errorf("expected 15, got %d", pts)
	}
}

func TestScoreCrashLoopBackOff_InitContainer(t *testing.T) {
	pod := corev1.Pod{}
	pod.Status.InitContainerStatuses = []corev1.ContainerStatus{
		{
			State: corev1.ContainerState{
				Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"},
			},
		},
	}
	pts, _ := scoreCrashLoopBackOff(pod, 15)
	if pts != 15 {
		t.Errorf("expected 15 for init container CrashLoopBackOff, got %d", pts)
	}
}

func TestScoreCrashLoopBackOff_NotDetected(t *testing.T) {
	pod := corev1.Pod{}
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{
		{
			State: corev1.ContainerState{
				Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating"},
			},
		},
	}
	pts, _ := scoreCrashLoopBackOff(pod, 15)
	if pts != 0 {
		t.Errorf("expected 0, got %d", pts)
	}
}

// --- scoreNoResources ---

func TestScoreNoResources_NoContainers(t *testing.T) {
	pts, _ := scoreNoResources(corev1.Pod{}, 10)
	if pts != 10 {
		t.Errorf("expected 10 for pod with no containers, got %d", pts)
	}
}

func TestScoreNoResources_AllEmpty(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{{Name: "app"}}
	pts, _ := scoreNoResources(pod, 10)
	if pts != 10 {
		t.Errorf("expected 10 when containers have no resources, got %d", pts)
	}
}

func TestScoreNoResources_WithRequests(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{
		{
			Name: "app",
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceCPU: resource.MustParse("100m"),
				},
			},
		},
	}
	pts, _ := scoreNoResources(pod, 10)
	if pts != 0 {
		t.Errorf("expected 0 when a container has resource requests, got %d", pts)
	}
}

func TestScoreNoResources_InitContainerWithRequests(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.InitContainers = []corev1.Container{
		{
			Name: "init",
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceCPU: resource.MustParse("50m"),
				},
			},
		},
	}
	pts, _ := scoreNoResources(pod, 10)
	if pts != 0 {
		t.Errorf("expected 0 when an init container has resource requests, got %d", pts)
	}
}

func TestScoreNoResources_WithLimits(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{
		{
			Name: "app",
			Resources: corev1.ResourceRequirements{
				Limits: corev1.ResourceList{
					corev1.ResourceMemory: resource.MustParse("128Mi"),
				},
			},
		},
	}
	pts, _ := scoreNoResources(pod, 10)
	if pts != 0 {
		t.Errorf("expected 0 when a container has resource limits, got %d", pts)
	}
}

// --- scoreDebugName ---

func TestScoreDebugName(t *testing.T) {
	cases := []struct {
		name     string
		expected int
	}{
		{"nginx-debug-pod", 15},
		{"TEST-RUNNER", 15},
		{"shell-access", 15},
		{"ubuntu-helper", 15},
		{"busybox-probe", 15},
		{"curl-tester", 15},
		{"my-app-v2", 0},
		{"worker-123", 0},
	}
	for _, tc := range cases {
		pod := corev1.Pod{}
		pod.Name = tc.name
		pts, _ := scoreDebugName(pod, 15)
		if pts != tc.expected {
			t.Errorf("name=%q: expected %d, got %d", tc.name, tc.expected, pts)
		}
	}
}

// --- scoreDefaultServiceAccount ---

func TestScoreDefaultServiceAccount(t *testing.T) {
	cases := []struct {
		sa       string
		expected int
	}{
		{"default", 5},
		{"", 5},
		{"my-service-account", 0},
	}
	for _, tc := range cases {
		pod := corev1.Pod{}
		pod.Spec.ServiceAccountName = tc.sa
		pts, _ := scoreDefaultServiceAccount(pod, 5)
		if pts != tc.expected {
			t.Errorf("sa=%q: expected %d, got %d", tc.sa, tc.expected, pts)
		}
	}
}

// --- scoreLatestImageTag ---

func TestScoreLatestImageTag_LatestTag(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{{Name: "app", Image: "nginx:latest"}}
	pts, reason := scoreLatestImageTag(pod, 10)
	if pts != 10 {
		t.Errorf("expected 10 for :latest image, got %d", pts)
	}
	if reason == "" {
		t.Error("expected a reason string")
	}
}

func TestScoreLatestImageTag_NoTag(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{{Name: "app", Image: "nginx"}}
	pts, _ := scoreLatestImageTag(pod, 10)
	if pts != 10 {
		t.Errorf("expected 10 for image with no tag, got %d", pts)
	}
}

func TestScoreLatestImageTag_PinnedTag(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{{Name: "app", Image: "nginx:1.25.3"}}
	pts, _ := scoreLatestImageTag(pod, 10)
	if pts != 0 {
		t.Errorf("expected 0 for pinned image tag, got %d", pts)
	}
}

func TestScoreLatestImageTag_InitContainerLatest(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{{Name: "app", Image: "myapp:v1.0"}}
	pod.Spec.InitContainers = []corev1.Container{{Name: "init", Image: "busybox:latest"}}
	pts, _ := scoreLatestImageTag(pod, 10)
	if pts != 10 {
		t.Errorf("expected 10 when an init container uses :latest, got %d", pts)
	}
}

func TestScoreLatestImageTag_RegistryWithPort_NoTag(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{{Name: "app", Image: "registry.io:5000/myapp"}}
	pts, _ := scoreLatestImageTag(pod, 10)
	if pts != 10 {
		t.Errorf("expected 10 for image with registry port but no image tag, got %d", pts)
	}
}

func TestScoreLatestImageTag_RegistryWithPort_PinnedTag(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{{Name: "app", Image: "registry.io:5000/myapp:v2"}}
	pts, _ := scoreLatestImageTag(pod, 10)
	if pts != 0 {
		t.Errorf("expected 0 for registry image with pinned tag, got %d", pts)
	}
}

func TestScoreLatestImageTag_NoContainers(t *testing.T) {
	pts, _ := scoreLatestImageTag(corev1.Pod{}, 10)
	if pts != 0 {
		t.Errorf("expected 0 for pod with no containers, got %d", pts)
	}
}

// --- AboveThreshold ---

func TestAboveThreshold(t *testing.T) {
	results := []Result{
		{Score: 30},
		{Score: 70},
		{Score: 100},
	}
	filtered := AboveThreshold(results, 70)
	if len(filtered) != 2 {
		t.Errorf("expected 2 results, got %d", len(filtered))
	}
	for _, r := range filtered {
		if r.Score < 70 {
			t.Errorf("result with score %d should have been filtered out", r.Score)
		}
	}
}

// --- Score integration ---

func TestScore_BarePodAllSignals(t *testing.T) {
	pod := corev1.Pod{}
	pod.Name = "nginx-debug"
	pod.Namespace = "default"
	pod.Status.Phase = corev1.PodFailed

	result := Score(pod, Input{Weights: DefaultWeights()})

	expected := 50 + // no ownerReferences
		10 + // no Service match
		10 + // no labels
		5 + // namespace=default
		20 + // phase=Failed
		10 + // no resource requests/limits
		15 + // debug-like name
		5 // serviceAccountName=default
	if result.Score != expected {
		t.Errorf("expected score %d, got %d (reasons: %v)", expected, result.Score, result.Reasons)
	}
	if len(result.Reasons) == 0 {
		t.Error("expected at least one reason")
	}
}

func TestScore_OwnedPodNoOwnerRefSignal(t *testing.T) {
	pod := corev1.Pod{}
	pod.Name = "my-app-pod"
	pod.Namespace = "production"
	pod.Labels = map[string]string{"app": "my-app"}
	pod.Spec.ServiceAccountName = "my-sa"
	pod.OwnerReferences = []metav1.OwnerReference{{Kind: "ReplicaSet", Name: "rs-abc"}}
	pod.Status.Phase = corev1.PodRunning
	pod.Spec.Containers = []corev1.Container{
		{
			Name: "app",
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("100m")},
			},
		},
	}

	svc := corev1.Service{}
	svc.Namespace = "production"
	svc.Spec.Selector = map[string]string{"app": "my-app"}

	in := Input{Services: []corev1.Service{svc}, Weights: DefaultWeights()}
	in.IndexServices()
	result := Score(pod, in)

	if result.Score != 0 {
		t.Errorf("expected score 0 for healthy owned pod, got %d (reasons: %v)", result.Score, result.Reasons)
	}
}

func TestScore_AllZeroWeights(t *testing.T) {
	pod := corev1.Pod{}
	pod.Name = "nginx-debug"
	pod.Namespace = "default"

	result := Score(pod, Input{Weights: Weights{}})
	if result.Score != 0 {
		t.Errorf("all-zero weights should produce score 0, got %d", result.Score)
	}
}

func TestScore_CustomWeights(t *testing.T) {
	pod := corev1.Pod{}
	pod.Name = "bare-pod"
	pod.Namespace = "production"

	w := DefaultWeights()
	w.NoOwnerRefs = 100
	w.NoLabels = 0

	result := Score(pod, Input{Weights: w})

	if result.Score < 100 {
		t.Errorf("expected no_owner_refs weight of 100 to be applied, got score %d", result.Score)
	}
	for _, r := range result.Reasons {
		if r == "no labels (+10)" {
			t.Error("no_labels signal should be suppressed when weight is 0")
		}
	}
}

// --- scoreNoResources: CPU/memory only semantics ---

func TestScoreNoResources_NonCPUMemoryResourceIgnored(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{
		{
			Name: "app",
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					"example.com/gpu": resource.MustParse("1"),
				},
			},
		},
	}
	pts, _ := scoreNoResources(pod, 10)
	if pts != 10 {
		t.Errorf("non-CPU/memory resource should not satisfy the rule; expected +10, got %d", pts)
	}
}

func TestScoreNoResources_CPUSatisfiesRule(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{
		{
			Name: "app",
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceCPU: resource.MustParse("250m"),
				},
			},
		},
	}
	pts, _ := scoreNoResources(pod, 10)
	if pts != 0 {
		t.Errorf("CPU request should satisfy the rule; expected 0, got %d", pts)
	}
}

func TestScoreNoResources_MemorySatisfiesRule(t *testing.T) {
	pod := corev1.Pod{}
	pod.Spec.Containers = []corev1.Container{
		{
			Name: "app",
			Resources: corev1.ResourceRequirements{
				Limits: corev1.ResourceList{
					corev1.ResourceMemory: resource.MustParse("256Mi"),
				},
			},
		},
	}
	pts, _ := scoreNoResources(pod, 10)
	if pts != 0 {
		t.Errorf("memory limit should satisfy the rule; expected 0, got %d", pts)
	}
}

// --- scoreNoServiceMatch: selector edge cases ---

func TestScoreNoServiceMatch_MultiLabelSelectorAllMatch(t *testing.T) {
	pod := corev1.Pod{}
	pod.Namespace = "default"
	pod.Labels = map[string]string{"app": "nginx", "env": "prod", "tier": "frontend"}

	svc := corev1.Service{}
	svc.Namespace = "default"
	svc.Spec.Selector = map[string]string{"app": "nginx", "env": "prod"}

	pts, _ := scoreNoServiceMatch(pod, []corev1.Service{svc}, 10)
	if pts != 0 {
		t.Errorf("all selector labels match; expected 0, got %d", pts)
	}
}

func TestScoreNoServiceMatch_MultiLabelSelectorPartialMatch(t *testing.T) {
	pod := corev1.Pod{}
	pod.Namespace = "default"
	pod.Labels = map[string]string{"app": "nginx"}

	svc := corev1.Service{}
	svc.Namespace = "default"
	svc.Spec.Selector = map[string]string{"app": "nginx", "env": "prod"}

	pts, _ := scoreNoServiceMatch(pod, []corev1.Service{svc}, 10)
	if pts != 10 {
		t.Errorf("partial selector match should not satisfy; expected +10, got %d", pts)
	}
}

func TestScoreNoServiceMatch_MissingLabelKey(t *testing.T) {
	pod := corev1.Pod{}
	pod.Namespace = "default"
	pod.Labels = map[string]string{"version": "v1"}

	svc := corev1.Service{}
	svc.Namespace = "default"
	svc.Spec.Selector = map[string]string{"app": "nginx"}

	pts, _ := scoreNoServiceMatch(pod, []corev1.Service{svc}, 10)
	if pts != 10 {
		t.Errorf("missing label key should not match; expected +10, got %d", pts)
	}
}

func TestScoreNoServiceMatch_NilPodLabels(t *testing.T) {
	pod := corev1.Pod{}
	pod.Namespace = "default"
	// pod.Labels is nil

	svc := corev1.Service{}
	svc.Namespace = "default"
	svc.Spec.Selector = map[string]string{"app": "nginx"}

	pts, _ := scoreNoServiceMatch(pod, []corev1.Service{svc}, 10)
	if pts != 10 {
		t.Errorf("nil pod labels should not match any selector; expected +10, got %d", pts)
	}
}

// --- Input.IndexServices ---

func TestIndexServices_LookupByNamespace(t *testing.T) {
	svc1 := corev1.Service{}
	svc1.Namespace = "ns-a"
	svc1.Spec.Selector = map[string]string{"app": "alpha"}

	svc2 := corev1.Service{}
	svc2.Namespace = "ns-b"
	svc2.Spec.Selector = map[string]string{"app": "beta"}

	in := Input{Services: []corev1.Service{svc1, svc2}, Weights: DefaultWeights()}
	in.IndexServices()

	pod := corev1.Pod{}
	pod.Namespace = "ns-a"
	pod.Labels = map[string]string{"app": "alpha"}

	result := Score(pod, in)
	for _, r := range result.Reasons {
		if r == "no Service match (+10)" {
			t.Errorf("pod in ns-a should match svc1; got reason %q", r)
		}
	}
}

func TestIndexServices_NoPollution(t *testing.T) {
	svc := corev1.Service{}
	svc.Namespace = "ns-a"
	svc.Spec.Selector = map[string]string{"app": "alpha"}

	in := Input{Services: []corev1.Service{svc}}
	in.IndexServices()

	pod := corev1.Pod{}
	pod.Namespace = "ns-b"
	pod.Labels = map[string]string{"app": "alpha"}

	pts, _ := scoreNoServiceMatch(pod, in.servicesByNS[pod.Namespace], 10)
	if pts != 10 {
		t.Errorf("service from ns-a must not match pod in ns-b; expected +10, got %d", pts)
	}
}
