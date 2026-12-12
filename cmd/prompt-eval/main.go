package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Caddinsk/prompt-eval/internal/config"
	"github.com/Caddinsk/prompt-eval/internal/report"
	"github.com/Caddinsk/prompt-eval/internal/runner"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "init" {
		out := "evals.json"
		if len(os.Args) > 2 {
			out = os.Args[2]
		}
		raw, _ := json.MarshalIndent(config.SampleSuite(), "", "  ")
		if err := os.WriteFile(out, append(raw, '\n'), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", out, err)
			os.Exit(1)
		}
		fmt.Printf("Created starter evaluation suite: %s\n", out)
		return
	}

	suitePath := flag.String("suite", "examples/evals.json", "Path to evaluation suite JSON")
	concurrency := flag.Int("concurrency", 4, "Concurrent worker count")
	timeout := flag.Duration("timeout", 30*time.Second, "Timeout per LLM request")
	htmlOut := flag.String("html", "", "Write Dark Noir HTML report to file")
	mdOut := flag.String("md", "", "Write GitHub Markdown summary to file")
	jsonOut := flag.String("json", "", "Write full JSON report to file")
	flag.Parse()

	suite, err := config.LoadSuite(*suitePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	rep, err := runner.Execute(context.Background(), suite, *concurrency, *timeout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Execution error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n  prompt-eval · %s\n  ========================================================\n", rep.SuiteName)
	for _, s := range rep.Summaries {
		fmt.Printf("  %-14s (%-16s)  Pass: %5.1f%% (%d/%d)  p50/p95: %.1f/%.1fms  Cost: $%.5f\n",
			s.ProviderName, s.Model, s.PassRatePct, s.Passed, s.Total, s.P50LatencyMs, s.P95LatencyMs, s.TotalCostUSD)
	}
	fmt.Printf("  ========================================================\n")
	fmt.Printf("  Overall: %.1f%% (gate >= %.1f%%) · Duration: %.1f ms\n\n", rep.OverallPass, rep.MinPassRate, rep.DurationMs)

	if *htmlOut != "" {
		h, err := report.RenderHTML(rep)
		if err == nil {
			_ = os.WriteFile(*htmlOut, []byte(h), 0644)
			fmt.Printf("  HTML report written to %s\n", *htmlOut)
		}
	}
	if *mdOut != "" {
		_ = os.WriteFile(*mdOut, []byte(report.RenderMarkdown(rep)), 0644)
		fmt.Printf("  Markdown summary written to %s\n", *mdOut)
	}
	if *jsonOut != "" {
		raw, _ := json.MarshalIndent(rep, "", "  ")
		_ = os.WriteFile(*jsonOut, append(raw, '\n'), 0644)
		fmt.Printf("  JSON report written to %s\n", *jsonOut)
	}

	if !rep.MeetsGate {
		fmt.Fprintf(os.Stderr, "FAIL: pass rate %.1f%% is below required threshold %.1f%%\n", rep.OverallPass, rep.MinPassRate)
		os.Exit(2)
	}
}
