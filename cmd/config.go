package cmd

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/k-krew/columbo/internal/scoring"
)

// fileWeights mirrors scoring.Weights but uses pointer fields so that absent
// YAML keys can be distinguished from an explicit zero value.
type fileWeights struct {
	NoOwnerRefs           *int `yaml:"no_owner_refs"`
	NoServiceMatch        *int `yaml:"no_service_match"`
	NoLabels              *int `yaml:"no_labels"`
	SuspiciousNamespace   *int `yaml:"suspicious_namespace"`
	TerminalPhase         *int `yaml:"terminal_phase"`
	CrashLoopBackOff      *int `yaml:"crash_loop_backoff"`
	NoResources           *int `yaml:"no_resources"`
	DebugName             *int `yaml:"debug_name"`
	DefaultServiceAccount *int `yaml:"default_service_account"`
	LatestImageTag        *int `yaml:"latest_image_tag"`
}

// fileConfig is the schema for .columbo.yaml.
type fileConfig struct {
	Threshold *int        `yaml:"threshold"`
	Weights   fileWeights `yaml:"weights"`
}

func loadConfigFile(path string) (*fileConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config file: %w", err)
	}
	var fc fileConfig
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return nil, fmt.Errorf("cannot parse config file: %w", err)
	}
	if fc.Threshold != nil && *fc.Threshold < 0 {
		return nil, fmt.Errorf("threshold must be >= 0, got %d", *fc.Threshold)
	}
	if err := validateFileWeights(fc.Weights); err != nil {
		return nil, err
	}
	return &fc, nil
}

func validateFileWeights(fw fileWeights) error {
	fields := []struct {
		name string
		val  *int
	}{
		{"no_owner_refs", fw.NoOwnerRefs},
		{"no_service_match", fw.NoServiceMatch},
		{"no_labels", fw.NoLabels},
		{"suspicious_namespace", fw.SuspiciousNamespace},
		{"terminal_phase", fw.TerminalPhase},
		{"crash_loop_backoff", fw.CrashLoopBackOff},
		{"no_resources", fw.NoResources},
		{"debug_name", fw.DebugName},
		{"default_service_account", fw.DefaultServiceAccount},
		{"latest_image_tag", fw.LatestImageTag},
	}
	for _, f := range fields {
		if f.val != nil && *f.val < 0 {
			return fmt.Errorf("weights.%s must be >= 0, got %d", f.name, *f.val)
		}
	}
	return nil
}

// applyFileWeights merges the non-nil fields from fw into base and returns the
// result. Fields absent from the file keep their base (default) value.
func applyFileWeights(base scoring.Weights, fw fileWeights) scoring.Weights {
	if fw.NoOwnerRefs != nil {
		base.NoOwnerRefs = *fw.NoOwnerRefs
	}
	if fw.NoServiceMatch != nil {
		base.NoServiceMatch = *fw.NoServiceMatch
	}
	if fw.NoLabels != nil {
		base.NoLabels = *fw.NoLabels
	}
	if fw.SuspiciousNamespace != nil {
		base.SuspiciousNamespace = *fw.SuspiciousNamespace
	}
	if fw.TerminalPhase != nil {
		base.TerminalPhase = *fw.TerminalPhase
	}
	if fw.CrashLoopBackOff != nil {
		base.CrashLoopBackOff = *fw.CrashLoopBackOff
	}
	if fw.NoResources != nil {
		base.NoResources = *fw.NoResources
	}
	if fw.DebugName != nil {
		base.DebugName = *fw.DebugName
	}
	if fw.DefaultServiceAccount != nil {
		base.DefaultServiceAccount = *fw.DefaultServiceAccount
	}
	if fw.LatestImageTag != nil {
		base.LatestImageTag = *fw.LatestImageTag
	}
	return base
}
