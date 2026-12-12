package runner

import (
	"context"
	"testing"
	"time"

	"github.com/Caddinsk/prompt-eval/internal/config"
)

func TestExecuteSampleSuite(t *testing.T) {
	suite := config.SampleSuite()
	rep, err := Execute(context.Background(), suite, 4, 5*time.Second)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if len(rep.Summaries) != 2 {
		t.Fatalf("expected 2 provider summaries, got %d", len(rep.Summaries))
	}
	if len(rep.Outcomes) != 6 {
		t.Fatalf("expected 6 case outcomes, got %d", len(rep.Outcomes))
	}
	if !rep.MeetsGate || rep.OverallPass != 100.0 {
		t.Fatalf("expected 100%% pass and MeetsGate=true, got pass=%.1f%% gate=%v", rep.OverallPass, rep.MeetsGate)
	}
}
