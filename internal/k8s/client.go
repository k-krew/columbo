package k8s

import (
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// NewClient builds a Kubernetes clientset from the given kubeconfig path and
// context name. An empty context string means "use the current context".
func NewClient(kubeconfigPath, context string) (*kubernetes.Clientset, error) {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	loadingRules.ExplicitPath = kubeconfigPath

	overrides := &clientcmd.ConfigOverrides{}
	if context != "" {
		overrides.CurrentContext = context
	}

	clientConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules,
		overrides,
	)

	restConfig, err := clientConfig.ClientConfig()
	if err != nil {
		return nil, err
	}

	// Raise the client-side rate limit from the controller default (5 QPS /
	// burst 10) to values appropriate for a short-lived CLI tool. This
	// eliminates the "client-side throttling" delays when concurrent namespace
	// fetches saturate the default token bucket.
	restConfig.QPS = 50
	restConfig.Burst = 100

	return kubernetes.NewForConfig(restConfig)
}
