package assert

import (
	"testing"

	"github.com/Caddinsk/prompt-eval/internal/config"
)

func TestEvaluateAssertions(t *testing.T) {
	out := "```json\n{\"status\":\"ok\",\"language\":\"Go\",\"score\":99}\n```"
	assertions := []config.Assertion{
		{Type: "json_valid"},
		{Type: "json_keys", Values: []string{"status", "language", "score"}},
		{Type: "contains", Value: "go"},
		{Type: "not_contains", Value: "error"},
		{Type: "max_latency_ms", Max: 500},
		{Type: "max_tokens", Max: 50},
	}

	summary := Evaluate(out, 120.5, 22, assertions)
	if !summary.Passed || summary.Score != 1.0 {
		t.Fatalf("expected full pass (1.0), got passed=%v score=%.2f", summary.Passed, summary.Score)
	}
}

func TestEvaluateWeightedPartialFail(t *testing.T) {
	assertions := []config.Assertion{
		{Type: "regex", Value: `v\d+\.\d+\.\d+`, Weight: 3},
		{Type: "max_latency_ms", Max: 100, Weight: 1},
	}
	summary := Evaluate("Release v2.4.1 ready", 250.0, 10, assertions)
	if summary.Passed {
		t.Fatalf("expected failure due to latency")
	}
	if summary.Score != 0.75 {
		t.Fatalf("expected weighted score 0.75, got %.2f", summary.Score)
	}
}
