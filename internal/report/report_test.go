package report

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Caddinsk/prompt-eval/internal/config"
	"github.com/Caddinsk/prompt-eval/internal/runner"
)

func TestRenderHTMLAndMarkdown(t *testing.T) {
	rep, err := runner.Execute(context.Background(), config.SampleSuite(), 2, 2*time.Second)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	htmlOut, err := RenderHTML(rep)
	if err != nil {
		t.Fatalf("RenderHTML failed: %v", err)
	}
	if !strings.Contains(htmlOut, "prompt-eval") || !strings.Contains(htmlOut, "mock-fast") {
		t.Fatalf("HTML report missing expected content")
	}

	mdOut := RenderMarkdown(rep)
	if !strings.Contains(mdOut, "| **mock-fast**") || !strings.Contains(mdOut, "100.0%") {
		t.Fatalf("Markdown report missing expected table: %s", mdOut)
	}
}
