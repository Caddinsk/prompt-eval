package report

import (
	"fmt"
	"strings"

	"github.com/Caddinsk/prompt-eval/internal/runner"
)

func RenderMarkdown(rep *runner.RunReport) string {
	var b strings.Builder
	gate := "PASS"
	if !rep.MeetsGate {
		gate = "FAIL"
	}
	fmt.Fprintf(&b, "## prompt-eval · %s (`%s` — %.1f%%)\n\n", rep.SuiteName, gate, rep.OverallPass)
	b.WriteString("| Provider | Model | Pass Rate | Avg Score | p50 / p95 Latency | Tokens | Est. Cost |\n")
	b.WriteString("| :--- | :--- | :---: | :---: | :---: | :---: | :---: |\n")
	for _, s := range rep.Summaries {
		fmt.Fprintf(&b, "| **%s** | `%s` | %.1f%% (%d/%d) | %.1f%% | %.1f / %.1f ms | %d | $%.5f |\n",
			s.ProviderName, s.Model, s.PassRatePct, s.Passed, s.Total, s.AvgScorePct,
			s.P50LatencyMs, s.P95LatencyMs, s.TotalTokens, s.TotalCostUSD)
	}
	return b.String()
}
