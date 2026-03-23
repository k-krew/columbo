package k8s

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

// --- NamespaceExists ---

func TestNamespaceExists_Found(t *testing.T) {
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "my-ns"}}
	client := fake.NewClientset(ns)

	ok, err := NamespaceExists(context.Background(), client, "my-ns")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Error("expected namespace to be found")
	}
}

func TestNamespaceExists_NotFound(t *testing.T) {
	client := fake.NewClientset()

	ok, err := NamespaceExists(context.Background(), client, "missing-ns")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("expected namespace to not be found")
	}
}

func TestNamespaceExists_Forbidden(t *testing.T) {
	client := fake.NewClientset()
	client.Fake.PrependReactor("get", "namespaces",
		func(_ k8stesting.Action) (bool, runtime.Object, error) {
			return true, nil, apierrors.NewForbidden(
				schema.GroupResource{Resource: "namespaces"}, "my-ns", nil,
			)
		},
	)

	ok, err := NamespaceExists(context.Background(), client, "my-ns")
	if err != nil {
		t.Fatalf("expected no error for Forbidden, got: %v", err)
	}
	if !ok {
		t.Error("expected Forbidden to be treated as namespace existing")
	}
}

func TestNamespaceExists_TransientError(t *testing.T) {
	client := fake.NewClientset()
	client.Fake.PrependReactor("get", "namespaces",
		func(_ k8stesting.Action) (bool, runtime.Object, error) {
			return true, nil, apierrors.NewServiceUnavailable("cluster unavailable")
		},
	)

	_, err := NamespaceExists(context.Background(), client, "my-ns")
	if err == nil {
		t.Error("expected error for transient API failure")
	}
}

// --- UniqueNamespaces ---

func TestUniqueNamespaces_Nil(t *testing.T) {
	if ns := UniqueNamespaces(nil); len(ns) != 0 {
		t.Errorf("expected empty slice for nil pods, got %v", ns)
	}
}

func TestUniqueNamespaces_Deduplicated(t *testing.T) {
	pods := []corev1.Pod{
		{ObjectMeta: metav1.ObjectMeta{Namespace: "prod"}},
		{ObjectMeta: metav1.ObjectMeta{Namespace: "prod"}},
		{ObjectMeta: metav1.ObjectMeta{Namespace: "staging"}},
	}
	ns := UniqueNamespaces(pods)
	if len(ns) != 2 {
		t.Errorf("expected 2 unique namespaces, got %d: %v", len(ns), ns)
	}
}

// --- Pagination ---

func TestFetchPods_Pagination(t *testing.T) {
	// Build two pages of pods using a reactor that honours the Limit/Continue
	// fields. The fake client does not paginate natively so we simulate it.
	page1 := &corev1.PodList{
		Items: []corev1.Pod{
			{ObjectMeta: metav1.ObjectMeta{Name: "pod-1", Namespace: "default"}},
		},
		ListMeta: metav1.ListMeta{Continue: "page2-token"},
	}
	page2 := &corev1.PodList{
		Items: []corev1.Pod{
			{ObjectMeta: metav1.ObjectMeta{Name: "pod-2", Namespace: "default"}},
		},
	}

	client := fake.NewClientset()
	callCount := 0
	client.Fake.PrependReactor("list", "pods",
		func(action k8stesting.Action) (bool, runtime.Object, error) {
			la := action.(k8stesting.ListAction)
			callCount++
			if la.GetListRestrictions().Fields.Empty() && callCount == 1 {
				return true, page1, nil
			}
			return true, page2, nil
		},
	)

	pods, err := FetchPods(context.Background(), client, "default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pods) != 2 {
		t.Errorf("expected 2 pods across pages, got %d", len(pods))
	}
	if callCount != 2 {
		t.Errorf("expected 2 API calls for pagination, got %d", callCount)
	}
}
