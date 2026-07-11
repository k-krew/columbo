package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"

	"github.com/k-krew/columbo/internal/filter"
	"github.com/k-krew/columbo/internal/k8s"
	"github.com/k-krew/columbo/internal/output"
	"github.com/k-krew/columbo/internal/scoring"
)

const (
	exitOK         = 0 // no suspicious pods found
	exitSuspicious = 1 // suspicious pods detected
	exitError      = 2 // execution / API error
)

// exitCodeError signals that the process should exit with a specific code.
// It is not printed as an error message.
type exitCodeError struct {
	code int
}

func (e *exitCodeError) Error() string { return "" }

type config struct {
	kubeconfig       string
	context          string
	namespace        string
	threshold        int
	ageThreshold     string
	ignoreAnnotation string
	output           string
	explain          bool
	quiet            bool
	configFile       string
	thresholdChanged bool
}

var cfg config

var rootCmd = &cobra.Command{
	Use:   "columbo",
	Short: "Identify suspicious Kubernetes pods",
	Long: `Columbo inspects your cluster and scores pods by how likely they are
forgotten or abandoned. The higher the score, the more suspicious the pod.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("ignore-annotation") && cfg.ignoreAnnotation == "" {
			return fmt.Errorf("--ignore-annotation: value must not be empty; omit the flag to disable it or provide a key")
		}
		cfg.thresholdChanged = cmd.Flags().Changed("threshold")
		return run(&cfg)
	},
}

func init() {
	defaultKubeconfig := filepath.Join(os.Getenv("HOME"), ".kube", "config")

	rootCmd.Flags().StringVar(&cfg.kubeconfig, "kubeconfig", defaultKubeconfig, "path to kubeconfig file")
	rootCmd.Flags().StringVar(&cfg.context, "context", "", "kube context to use (default: current context)")
	rootCmd.Flags().StringVarP(&cfg.namespace, "namespace", "n", "", "namespace to inspect (default: all namespaces)")
	rootCmd.Flags().IntVar(&cfg.threshold, "threshold", 70, "minimum suspicion score to include in output")
	rootCmd.Flags().StringVar(&cfg.ageThreshold, "age-threshold", "7d", "minimum pod age to consider (e.g. 1h, 24h, 7d)")
	rootCmd.Flags().StringVar(&cfg.ignoreAnnotation, "ignore-annotation", "", "ignore pods annotated with this key when value is \"true\"; pass without value to use orphan-check/ignore")
	rootCmd.Flags().Lookup("ignore-annotation").NoOptDefVal = "orphan-check/ignore"
	rootCmd.Flags().StringVarP(&cfg.output, "output", "o", "text", "output format: text or json")
	rootCmd.Flags().BoolVar(&cfg.explain, "explain", false, "include per-pod scoring breakdown")
	rootCmd.Flags().BoolVarP(&cfg.quiet, "quiet", "q", false, "suppress all output (exit code only)")
	rootCmd.Flags().StringVar(&cfg.configFile, "config", "", "path to .columbo.yaml configuration file")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		var ec *exitCodeError
		if errors.As(err, &ec) {
			os.Exit(ec.code)
		}
		// --quiet suppresses normal output but errors are still written to
		// stderr so that callers can distinguish exit code 2 (execution error)
		// from a silent success or detection result.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitError)
	}
	os.Exit(exitOK)
}

func run(cfg *config) error {
	ageThreshold, err := filter.ParseAgeDuration(cfg.ageThreshold)
	if err != nil {
		return fmt.Errorf("--age-threshold: %w", err)
	}

	if cfg.output != "text" && cfg.output != "json" {
		return fmt.Errorf("--output: unknown format %q (must be text or json)", cfg.output)
	}

	if cfg.threshold < 0 {
		return fmt.Errorf("--threshold: must be >= 0, got %d", cfg.threshold)
	}

	weights := scoring.DefaultWeights()
	threshold := cfg.threshold

	configPath := cfg.configFile
	if configPath == "" {
		if _, err := os.Stat(".columbo.yaml"); err == nil {
			configPath = ".columbo.yaml"
		}
	}

	if configPath != "" {
		fc, err := loadConfigFile(configPath)
		if err != nil {
			return fmt.Errorf("--config: %w", err)
		}
		weights = applyFileWeights(weights, fc.Weights)
		if !cfg.thresholdChanged && fc.Threshold != nil {
			threshold = *fc.Threshold
		}
	}

	client, err := k8s.NewClient(cfg.kubeconfig, cfg.context)
	if err != nil {
		return fmt.Errorf("cannot build Kubernetes client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	now := time.Now()

	if cfg.namespace != "" {
		exists, err := k8s.NamespaceExists(ctx, client, cfg.namespace)
		if err != nil {
			return fmt.Errorf("cannot validate namespace %q: %w", cfg.namespace, err)
		}
		if !exists {
			return fmt.Errorf("namespace %q not found", cfg.namespace)
		}
	}

	pods, err := k8s.FetchPods(ctx, client, cfg.namespace)
	if err != nil {
		return fmt.Errorf("cannot fetch pods: %w", err)
	}

	pods = filter.ByOwnerKind(pods)
	pods = filter.ByAnnotation(pods, cfg.ignoreAnnotation)
	pods = filter.ByAge(pods, ageThreshold, now)

	// Fetch services only for the namespaces that remain after filtering.
	// When -n was provided we use that single namespace; otherwise we collect
	// the unique set from surviving pods so we never list services across all
	// namespaces when they aren't needed.
	var services []corev1.Service
	if cfg.namespace != "" {
		services, err = k8s.FetchServices(ctx, client, cfg.namespace)
	} else {
		services, err = k8s.FetchServicesForNamespaces(ctx, client, k8s.UniqueNamespaces(pods))
	}
	if err != nil {
		return fmt.Errorf("cannot fetch services: %w", err)
	}

	in := scoring.Input{
		Services: services,
		Weights:  weights,
	}
	in.IndexServices()

	var results []scoring.Result
	for _, pod := range pods {
		results = append(results, scoring.Score(pod, in))
	}
	results = scoring.AboveThreshold(results, threshold)
	sort.Slice(results, func(i, j int) bool {
		a, b := results[i], results[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if a.Pod.Namespace != b.Pod.Namespace {
			return a.Pod.Namespace < b.Pod.Namespace
		}
		return a.Pod.Name < b.Pod.Name
	})

	if !cfg.quiet {
		switch cfg.output {
		case "json":
			if err := output.JSON(os.Stdout, results, cfg.explain, now); err != nil {
				return fmt.Errorf("json output: %w", err)
			}
		case "text":
			if len(results) == 0 {
				if _, err := fmt.Fprintln(os.Stdout, "no suspicious pods found"); err != nil {
					return fmt.Errorf("text output: %w", err)
				}
			} else {
				if err := output.Text(os.Stdout, results, cfg.explain, now); err != nil {
					return fmt.Errorf("text output: %w", err)
				}
			}
		}
	}

	if len(results) > 0 {
		return &exitCodeError{code: exitSuspicious}
	}
	return nil
}
