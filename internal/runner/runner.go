package runner

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/Caddinsk/prompt-eval/internal/assert"
	"github.com/Caddinsk/prompt-eval/internal/config"
	"github.com/Caddinsk/prompt-eval/internal/provider"
)

type CaseOutcome struct {
	CaseID       string                   `json:"case_id"`
	ProviderName string                   `json:"provider"`
	Model        string                   `json:"model"`
	Prompt       string                   `json:"prompt"`
	Output       string                   `json:"output"`
	Error        string                   `json:"error,omitempty"`
	Passed       bool                     `json:"passed"`
	Score        float64                  `json:"score"`
	LatencyMs    float64                  `json:"latency_ms"`
	InputTokens  int                      `json:"input_tokens"`
	OutputTokens int                      `json:"output_tokens"`
	CostUSD      float64                  `json:"cost_usd"`
	Assertions   []assert.AssertionResult `json:"assertions"`
}

type ProviderSummary struct {
	ProviderName string  `json:"provider"`
	Model        string  `json:"model"`
	Total        int     `json:"total"`
	Passed       int     `json:"passed"`
	PassRatePct  float64 `json:"pass_rate_pct"`
	AvgScorePct  float64 `json:"avg_score_pct"`
	P50LatencyMs float64 `json:"p50_latency_ms"`
	P95LatencyMs float64 `json:"p95_latency_ms"`
	TotalTokens  int     `json:"total_tokens"`
	TotalCostUSD float64 `json:"total_cost_usd"`
}

type RunReport struct {
	SuiteName   string            `json:"suite_name"`
	Timestamp   string            `json:"timestamp"`
	DurationMs  float64           `json:"duration_ms"`
	OverallPass float64           `json:"overall_pass_pct"`
	MinPassRate float64           `json:"min_pass_rate"`
	MeetsGate   bool              `json:"meets_gate"`
	Summaries   []ProviderSummary `json:"summaries"`
	Outcomes    []CaseOutcome     `json:"outcomes"`
}

type job struct {
	idx  int
	prov config.ProviderConfig
	tc   config.TestCase
}

func Execute(ctx context.Context, suite *config.Suite, concurrency int, timeout time.Duration) (*RunReport, error) {
	if concurrency <= 0 {
		concurrency = 4
	}
	clients := make(map[string]provider.Client, len(suite.Providers))
	for _, p := range suite.Providers {
		cli, err := provider.NewClient(p, timeout)
		if err != nil {
			return nil, err
		}
		clients[p.Name] = cli
	}

	totalJobs := len(suite.Providers) * len(suite.Cases)
	jobs := make(chan job, totalJobs)
	outcomes := make([]CaseOutcome, totalJobs)

	idx := 0
	for _, p := range suite.Providers {
		for _, tc := range suite.Cases {
			jobs <- job{idx: idx, prov: p, tc: tc}
			idx++
		}
	}
	close(jobs)

	startAll := time.Now()
	var wg sync.WaitGroup
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				sys := j.tc.System
				if sys == "" {
					sys = suite.DefaultSystem
				}
				resp, err := clients[j.prov.Name].Complete(ctx, sys, j.tc.Prompt)
				if err != nil {
					outcomes[j.idx] = CaseOutcome{
						CaseID:       j.tc.ID,
						ProviderName: j.prov.Name,
						Model:        j.prov.Model,
						Prompt:       j.tc.Prompt,
						Error:        err.Error(),
						Passed:       false,
						Score:        0,
					}
					continue
				}
				ev := assert.Evaluate(resp.Text, resp.LatencyMs, resp.OutputTokens, j.tc.Assertions)
				outcomes[j.idx] = CaseOutcome{
					CaseID:       j.tc.ID,
					ProviderName: j.prov.Name,
					Model:        j.prov.Model,
					Prompt:       j.tc.Prompt,
					Output:       resp.Text,
					Passed:       ev.Passed,
					Score:        ev.Score,
					LatencyMs:    round2(resp.LatencyMs),
					InputTokens:  resp.InputTokens,
					OutputTokens: resp.OutputTokens,
					CostUSD:      resp.CostUSD,
					Assertions:   ev.Results,
				}
			}
		}()
	}
	wg.Wait()
	durMs := float64(time.Since(startAll).Microseconds()) / 1000.0

	summaries := buildSummaries(suite.Providers, outcomes)
	passedAll := 0
	for _, o := range outcomes {
		if o.Passed {
			passedAll++
		}
	}
	overallPct := 0.0
	if len(outcomes) > 0 {
		overallPct = round2(float64(passedAll) / float64(len(outcomes)) * 100.0)
	}

	return &RunReport{
		SuiteName:   suite.Name,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		DurationMs:  round2(durMs),
		OverallPass: overallPct,
		MinPassRate: suite.MinPassRate,
		MeetsGate:   overallPct >= suite.MinPassRate,
		Summaries:   summaries,
		Outcomes:    outcomes,
	}, nil
}

func buildSummaries(providers []config.ProviderConfig, outcomes []CaseOutcome) []ProviderSummary {
	out := make([]ProviderSummary, 0, len(providers))
	for _, p := range providers {
		s := ProviderSummary{ProviderName: p.Name, Model: p.Model}
		var lats []float64
		scoreSum := 0.0
		for _, o := range outcomes {
			if o.ProviderName != p.Name {
				continue
			}
			s.Total++
			if o.Passed {
				s.Passed++
			}
			scoreSum += o.Score
			s.TotalTokens += o.InputTokens + o.OutputTokens
			s.TotalCostUSD += o.CostUSD
			if o.Error == "" {
				lats = append(lats, o.LatencyMs)
			}
		}
		if s.Total > 0 {
			s.PassRatePct = round2(float64(s.Passed) / float64(s.Total) * 100.0)
			s.AvgScorePct = round2((scoreSum / float64(s.Total)) * 100.0)
		}
		sort.Float64s(lats)
		s.P50LatencyMs = round2(percentile(lats, 50))
		s.P95LatencyMs = round2(percentile(lats, 95))
		out = append(out, s)
	}
	return out
}

func percentile(sorted []float64, pct float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil((pct/100.0)*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
