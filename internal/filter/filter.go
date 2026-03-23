package filter

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
)

// ParseAgeDuration parses a duration string that supports d (days), h (hours),
// and m (minutes) suffixes, e.g. "7d", "24h", "30m".
func ParseAgeDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return 0, fmt.Errorf("invalid age-threshold %q: must be a number followed by d, h, or m", s)
	}

	unit := s[len(s)-1]
	valueStr := s[:len(s)-1]

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid age-threshold %q: %w", s, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("invalid age-threshold %q: value must be positive", s)
	}

	switch unit {
	case 'd':
		return time.Duration(value * float64(24*time.Hour)), nil
	case 'h':
		return time.Duration(value * float64(time.Hour)), nil
	case 'm':
		return time.Duration(value * float64(time.Minute)), nil
	default:
		return 0, fmt.Errorf("invalid age-threshold %q: unit must be d, h, or m", s)
	}
}

// ByAnnotation removes any pod that carries the given annotation key with the
// value "true". An empty annotationKey disables the filter entirely.
func ByAnnotation(pods []corev1.Pod, annotationKey string) []corev1.Pod {
	if annotationKey == "" {
		return pods
	}
	var result []corev1.Pod
	for _, pod := range pods {
		if strings.EqualFold(pod.Annotations[annotationKey], "true") {
			continue
		}
		result = append(result, pod)
	}
	return result
}

// ignoredOwnerKinds lists the controller kinds whose pods are always skipped.
var ignoredOwnerKinds = map[string]bool{
	"DaemonSet":   true,
	"StatefulSet": true,
}

// ByOwnerKind removes pods that are owned by a controller kind that should be
// ignored (DaemonSet and StatefulSet).
func ByOwnerKind(pods []corev1.Pod) []corev1.Pod {
	var result []corev1.Pod
	for _, pod := range pods {
		owned := false
		for _, ref := range pod.OwnerReferences {
			if ignoredOwnerKinds[ref.Kind] {
				owned = true
				break
			}
		}
		if !owned {
			result = append(result, pod)
		}
	}
	return result
}

// ByAge returns only the pods whose age is >= minAge.
// Pods without a start time are excluded (they haven't been scheduled yet).
func ByAge(pods []corev1.Pod, minAge time.Duration, now time.Time) []corev1.Pod {
	var result []corev1.Pod
	for _, pod := range pods {
		if pod.Status.StartTime == nil {
			continue
		}
		age := now.Sub(pod.Status.StartTime.Time)
		if age >= minAge {
			result = append(result, pod)
		}
	}
	return result
}
