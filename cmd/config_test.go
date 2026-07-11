package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/k-krew/columbo/internal/scoring"
)

// --- loadConfigFile ---

func TestLoadConfigFile_FullConfig(t *testing.T) {
	content := `
threshold: 80
weights:
  no_owner_refs: 60
  no_service_match: 5
  no_labels: 0
  suspicious_namespace: 10
  terminal_phase: 25
  crash_loop_backoff: 20
  no_resources: 8
  debug_name: 12
  default_service_account: 3
  latest_image_tag: 7
`
	fc := writeTemp(t, content)

	cfg, err := loadConfigFile(fc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Threshold == nil || *cfg.Threshold != 80 {
		t.Errorf("expected threshold 80, got %v", cfg.Threshold)
	}

	check := func(name string, got *int, want int) {
		t.Helper()
		if got == nil {
			t.Errorf("%s: expected %d, got nil", name, want)
			return
		}
		if *got != want {
			t.Errorf("%s: expected %d, got %d", name, want, *got)
		}
	}
	check("no_owner_refs", cfg.Weights.NoOwnerRefs, 60)
	check("no_service_match", cfg.Weights.NoServiceMatch, 5)
	check("no_labels", cfg.Weights.NoLabels, 0)
	check("suspicious_namespace", cfg.Weights.SuspiciousNamespace, 10)
	check("terminal_phase", cfg.Weights.TerminalPhase, 25)
	check("crash_loop_backoff", cfg.Weights.CrashLoopBackOff, 20)
	check("no_resources", cfg.Weights.NoResources, 8)
	check("debug_name", cfg.Weights.DebugName, 12)
	check("default_service_account", cfg.Weights.DefaultServiceAccount, 3)
	check("latest_image_tag", cfg.Weights.LatestImageTag, 7)
}

func TestLoadConfigFile_PartialConfig(t *testing.T) {
	content := `
threshold: 50
weights:
  no_owner_refs: 100
`
	fc := writeTemp(t, content)

	cfg, err := loadConfigFile(fc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Weights.NoOwnerRefs == nil || *cfg.Weights.NoOwnerRefs != 100 {
		t.Errorf("expected no_owner_refs 100, got %v", cfg.Weights.NoOwnerRefs)
	}
	if cfg.Weights.NoLabels != nil {
		t.Errorf("expected no_labels to be nil (unset), got %v", *cfg.Weights.NoLabels)
	}
}

func TestLoadConfigFile_EmptyFile(t *testing.T) {
	fc := writeTemp(t, "")

	cfg, err := loadConfigFile(fc)
	if err != nil {
		t.Fatalf("unexpected error on empty file: %v", err)
	}
	if cfg.Threshold != nil {
		t.Errorf("expected nil threshold for empty file, got %v", *cfg.Threshold)
	}
}

func TestLoadConfigFile_InvalidYAML(t *testing.T) {
	fc := writeTemp(t, "threshold: [not a number")

	_, err := loadConfigFile(fc)
	if err == nil {
		t.Error("expected error for invalid YAML, got nil")
	}
}

func TestLoadConfigFile_NegativeThreshold(t *testing.T) {
	fc := writeTemp(t, "threshold: -1")

	_, err := loadConfigFile(fc)
	if err == nil {
		t.Error("expected error for negative threshold, got nil")
	}
}

func TestLoadConfigFile_NegativeWeight(t *testing.T) {
	fc := writeTemp(t, "weights:\n  no_owner_refs: -5")

	_, err := loadConfigFile(fc)
	if err == nil {
		t.Error("expected error for negative weight, got nil")
	}
}

func TestLoadConfigFile_MissingFile(t *testing.T) {
	_, err := loadConfigFile(filepath.Join(t.TempDir(), "nonexistent.yaml"))
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

// --- validateFileWeights ---

func TestValidateFileWeights_AllNil(t *testing.T) {
	if err := validateFileWeights(fileWeights{}); err != nil {
		t.Errorf("expected no error for all-nil weights, got %v", err)
	}
}

func TestValidateFileWeights_ZeroAllowed(t *testing.T) {
	zero := 0
	fw := fileWeights{NoOwnerRefs: &zero}
	if err := validateFileWeights(fw); err != nil {
		t.Errorf("zero weight should be valid, got %v", err)
	}
}

func TestValidateFileWeights_NegativeRejected(t *testing.T) {
	neg := -1
	fw := fileWeights{DebugName: &neg}
	if err := validateFileWeights(fw); err == nil {
		t.Error("expected error for negative weight, got nil")
	}
}

// --- applyFileWeights ---

func TestApplyFileWeights_OverridesSetFields(t *testing.T) {
	base := scoring.DefaultWeights()
	val := 99
	fw := fileWeights{NoOwnerRefs: &val}

	result := applyFileWeights(base, fw)
	if result.NoOwnerRefs != 99 {
		t.Errorf("expected NoOwnerRefs 99, got %d", result.NoOwnerRefs)
	}
}

func TestApplyFileWeights_PreservesUnsetFields(t *testing.T) {
	base := scoring.DefaultWeights()
	fw := fileWeights{} // nothing set

	result := applyFileWeights(base, fw)
	if result != base {
		t.Errorf("empty fileWeights should leave base unchanged; got %+v", result)
	}
}

func TestApplyFileWeights_ZeroDisablesSignal(t *testing.T) {
	base := scoring.DefaultWeights()
	zero := 0
	fw := fileWeights{NoOwnerRefs: &zero}

	result := applyFileWeights(base, fw)
	if result.NoOwnerRefs != 0 {
		t.Errorf("expected NoOwnerRefs 0 (disabled), got %d", result.NoOwnerRefs)
	}
	if result.NoLabels != base.NoLabels {
		t.Errorf("unrelated field NoLabels should be unchanged")
	}
}

func TestApplyFileWeights_AllFieldsOverridden(t *testing.T) {
	base := scoring.DefaultWeights()
	v := func(n int) *int { return &n }

	fw := fileWeights{
		NoOwnerRefs:           v(1),
		NoServiceMatch:        v(2),
		NoLabels:              v(3),
		SuspiciousNamespace:   v(4),
		TerminalPhase:         v(5),
		CrashLoopBackOff:      v(6),
		NoResources:           v(7),
		DebugName:             v(8),
		DefaultServiceAccount: v(9),
		LatestImageTag:        v(10),
	}

	result := applyFileWeights(base, fw)
	want := scoring.Weights{
		NoOwnerRefs:           1,
		NoServiceMatch:        2,
		NoLabels:              3,
		SuspiciousNamespace:   4,
		TerminalPhase:         5,
		CrashLoopBackOff:      6,
		NoResources:           7,
		DebugName:             8,
		DefaultServiceAccount: 9,
		LatestImageTag:        10,
	}
	if result != want {
		t.Errorf("expected %+v, got %+v", want, result)
	}
}

// writeTemp writes content to a temp file and returns its path.
func writeTemp(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	if err != nil {
		t.Fatalf("cannot create temp file: %v", err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("cannot write temp file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("cannot close temp file: %v", err)
	}
	return f.Name()
}
