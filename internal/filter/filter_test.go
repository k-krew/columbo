package filter

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// --- ParseAgeDuration ---

func TestParseAgeDuration_Valid(t *testing.T) {
	cases := []struct {
		input    string
		expected time.Duration
	}{
		{"7d", 7 * 24 * time.Hour},
		{"24h", 24 * time.Hour},
		{"30m", 30 * time.Minute},
		{"1d", 24 * time.Hour},
	}
	for _, tc := range cases {
		d, err := ParseAgeDuration(tc.input)
		if err != nil {
			t.Errorf("%q: unexpected error: %v", tc.input, err)
		}
		if d != tc.expected {
			t.Errorf("%q: expected %v, got %v", tc.input, tc.expected, d)
		}
	}
}

func TestParseAgeDuration_InvalidUnit(t *testing.T) {
	_, err := ParseAgeDuration("7s")
	if err == nil {
		t.Error("expected error for unsupported unit 's'")
	}
}

func TestParseAgeDuration_ZeroValue(t *testing.T) {
	_, err := ParseAgeDuration("0d")
	if err == nil {
		t.Error("expected error for zero value")
	}
	// error message must not contain "<nil>"
	if err != nil && err.Error() == "" {
		t.Error("expected a non-empty error message")
	}
}

func TestParseAgeDuration_NegativeValue(t *testing.T) {
	_, err := ParseAgeDuration("-3d")
	if err == nil {
		t.Error("expected error for negative value")
	}
}

func TestParseAgeDuration_NonNumeric(t *testing.T) {
	_, err := ParseAgeDuration("abcd")
	if err == nil {
		t.Error("expected error for non-numeric input")
	}
}

func TestParseAgeDuration_TooShort(t *testing.T) {
	_, err := ParseAgeDuration("d")
	if err == nil {
		t.Error("expected error for too-short input")
	}
}

// --- ByAnnotation ---

func TestByAnnotation_CaseInsensitive(t *testing.T) {
	cases := []struct {
		value   string
		ignored bool
	}{
		{"true", true},
		{"True", true},
		{"TRUE", true},
		{"false", false},
		{"1", false},
		{"", false},
	}
	for _, tc := range cases {
		pod := corev1.Pod{}
		pod.Annotations = map[string]string{"orphan-check/ignore": tc.value}
		result := ByAnnotation([]corev1.Pod{pod}, "orphan-check/ignore")
		if tc.ignored && len(result) != 0 {
			t.Errorf("value=%q: pod should have been filtered out", tc.value)
		}
		if !tc.ignored && len(result) != 1 {
			t.Errorf("value=%q: pod should not have been filtered out", tc.value)
		}
	}
}

func TestByAnnotation_EmptyKey_NoOp(t *testing.T) {
	pod := corev1.Pod{}
	pod.Annotations = map[string]string{"orphan-check/ignore": "true"}
	result := ByAnnotation([]corev1.Pod{pod}, "")
	if len(result) != 1 {
		t.Error("empty annotation key should be a no-op")
	}
}

// --- ByAge ---

func startTime(t time.Time) *metav1.Time {
	mt := metav1.NewTime(t)
	return &mt
}

func TestByAge_FiltersYoungPods(t *testing.T) {
	now := time.Now()
	old := corev1.Pod{}
	old.Status.StartTime = startTime(now.Add(-10 * 24 * time.Hour))
	young := corev1.Pod{}
	young.Status.StartTime = startTime(now.Add(-1 * 24 * time.Hour))

	result := ByAge([]corev1.Pod{old, young}, 7*24*time.Hour, now)
	if len(result) != 1 {
		t.Errorf("expected 1 pod, got %d", len(result))
	}
}

func TestByAge_NoStartTime_Excluded(t *testing.T) {
	pod := corev1.Pod{}
	result := ByAge([]corev1.Pod{pod}, time.Hour, time.Now())
	if len(result) != 0 {
		t.Error("pod with no start time should be excluded")
	}
}
