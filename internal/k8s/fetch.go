package k8s

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// NamespaceExists checks whether a namespace exists in the cluster.
//
// Return semantics:
//   - (true,  nil) — namespace found.
//   - (false, nil) — namespace not found (404).
//   - (true,  nil) — namespace GET is forbidden (RBAC). The namespace is
//     assumed to exist because the user likely has pod list access even when
//     they cannot GET the namespace object itself. This avoids a false
//     "namespace not found" error under restricted RBAC.
//   - (false, err) — any other API error (timeout, server error, …).
func NamespaceExists(ctx context.Context, client kubernetes.Interface, namespace string) (bool, error) {
	_, err := client.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		if apierrors.IsForbidden(err) {
			return true, nil
		}
		return false, err
	}
	return true, nil
}

const pageSize = 50

// UniqueNamespaces returns the distinct set of namespaces present in pods.
func UniqueNamespaces(pods []corev1.Pod) []string {
	seen := make(map[string]struct{}, len(pods))
	for _, p := range pods {
		seen[p.Namespace] = struct{}{}
	}
	ns := make([]string, 0, len(seen))
	for k := range seen {
		ns = append(ns, k)
	}
	return ns
}

// FetchServicesForNamespaces fetches services from all given namespaces
// concurrently and merges the results. An empty list returns nothing.
func FetchServicesForNamespaces(ctx context.Context, client kubernetes.Interface, namespaces []string) ([]corev1.Service, error) {
	if len(namespaces) == 0 {
		return nil, nil
	}

	type result struct {
		svcs []corev1.Service
		err  error
	}

	ch := make(chan result, len(namespaces))
	for _, ns := range namespaces {
		ns := ns
		go func() {
			svcs, err := FetchServices(ctx, client, ns)
			ch <- result{svcs, err}
		}()
	}

	var all []corev1.Service
	for range namespaces {
		r := <-ch
		if r.err != nil {
			return nil, r.err
		}
		all = append(all, r.svcs...)
	}
	return all, nil
}

// FetchPods returns all pods in the given namespace, or across all namespaces
// when namespace is an empty string. It handles API pagination automatically.
func FetchPods(ctx context.Context, client kubernetes.Interface, namespace string) ([]corev1.Pod, error) {
	var pods []corev1.Pod
	opts := metav1.ListOptions{Limit: pageSize}
	for {
		list, err := client.CoreV1().Pods(namespace).List(ctx, opts)
		if err != nil {
			return nil, err
		}
		pods = append(pods, list.Items...)
		if list.Continue == "" {
			break
		}
		opts.Continue = list.Continue
	}
	return pods, nil
}

// FetchServices returns all services in the given namespace, or across all
// namespaces when namespace is an empty string. It handles API pagination automatically.
func FetchServices(ctx context.Context, client kubernetes.Interface, namespace string) ([]corev1.Service, error) {
	var services []corev1.Service
	opts := metav1.ListOptions{Limit: pageSize}
	for {
		list, err := client.CoreV1().Services(namespace).List(ctx, opts)
		if err != nil {
			return nil, err
		}
		services = append(services, list.Items...)
		if list.Continue == "" {
			break
		}
		opts.Continue = list.Continue
	}
	return services, nil
}
