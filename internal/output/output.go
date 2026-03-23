package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/k-krew/columbo/internal/scoring"
)

type jsonPod struct {
	Namespace string   `json:"namespace"`
	Pod       string   `json:"pod"`
	Score     int      `json:"score"`
	Age       string   `json:"age"`
	Reasons   []string `json:"reasons,omitempty"`
}

// FormatAge returns a compact human-readable age string (e.g. "6d", "3h", "5m").
func FormatAge(start time.Time, now time.Time) string {
	d := now.Sub(start)
	if d < 0 {
		return "0s"
	}
	days := int(d.Hours() / 24)
	if days >= 1 {
		return fmt.Sprintf("%dd", days)
	}
	hours := int(d.Hours())
	if hours >= 1 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", int(d.Minutes()))
}

// Text writes a tabular NAMESPACE / POD / SCORE / AGE table to w.
// When explain is true it appends a per-pod reasons block below each row.
func Text(w io.Writer, results []scoring.Result, explain bool, now time.Time) {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "NAMESPACE\tPOD\tSCORE\tAGE")

	for _, r := range results {
		age := "-"
		if r.Pod.Status.StartTime != nil {
			age = FormatAge(r.Pod.Status.StartTime.Time, now)
		}
		fmt.Fprintf(tw, "%s\t%s\t%d\t%s\n",
			r.Pod.Namespace,
			r.Pod.Name,
			r.Score,
			age,
		)
	}
	tw.Flush()

	if explain {
		fmt.Fprintln(w)
		for _, r := range results {
			fmt.Fprintf(w, "%s/%s   score: %d\n", r.Pod.Namespace, r.Pod.Name, r.Score)
			for _, reason := range r.Reasons {
				fmt.Fprintf(w, "  - %s\n", reason)
			}
			fmt.Fprintln(w, strings.Repeat("-", 40))
		}
	}
}

// JSON writes results as a JSON array to w, matching the PRD schema.
// When explain is false the "reasons" field is omitted from each entry.
func JSON(w io.Writer, results []scoring.Result, explain bool, now time.Time) error {
	entries := make([]jsonPod, 0, len(results))
	for _, r := range results {
		age := "-"
		if r.Pod.Status.StartTime != nil {
			age = FormatAge(r.Pod.Status.StartTime.Time, now)
		}
		entry := jsonPod{
			Namespace: r.Pod.Namespace,
			Pod:       r.Pod.Name,
			Score:     r.Score,
			Age:       age,
		}
		if explain {
			entry.Reasons = r.Reasons
		}
		entries = append(entries, entry)
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(entries)
}
