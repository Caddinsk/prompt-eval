package assert

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/Caddinsk/prompt-eval/internal/config"
)

type AssertionResult struct {
	Type   string  `json:"type"`
	Passed bool    `json:"passed"`
	Weight float64 `json:"weight"`
	Detail string  `json:"detail"`
}

type EvalSummary struct {
	Passed  bool              `json:"passed"`
	Score   float64           `json:"score"` // 0.0 to 1.0 weighted score
	Results []AssertionResult `json:"results"`
}

// ExtractJSON strips optional markdown code fences before JSON validation.
func ExtractJSON(output string) string {
	s := strings.TrimSpace(output)
	if strings.HasPrefix(s, "```") {
		lines := strings.Split(s, "\n")
		if len(lines) >= 3 {
			s = strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
		}
	}
	return s
}

func Evaluate(output string, latencyMs float64, outputTokens int, assertions []config.Assertion) EvalSummary {
	if len(assertions) == 0 {
		return EvalSummary{Passed: true, Score: 1.0}
	}

	results := make([]AssertionResult, 0, len(assertions))
	totalWeight := 0.0
	passedWeight := 0.0
	allPassed := true

	for _, a := range assertions {
		w := a.Weight
		if w <= 0 {
			w = 1.0
		}
		totalWeight += w
		res := checkOne(output, latencyMs, outputTokens, a)
		res.Weight = w
		if res.Passed {
			passedWeight += w
		} else {
			allPassed = false
		}
		results = append(results, res)
	}

	score := 0.0
	if totalWeight > 0 {
		score = passedWeight / totalWeight
	}
	return EvalSummary{Passed: allPassed, Score: score, Results: results}
}

func checkOne(output string, latencyMs float64, outputTokens int, a config.Assertion) AssertionResult {
	switch strings.ToLower(a.Type) {
	case "contains":
		ok := strings.Contains(strings.ToLower(output), strings.ToLower(a.Value))
		return AssertionResult{Type: a.Type, Passed: ok, Detail: fmt.Sprintf("contains %q", a.Value)}

	case "not_contains":
		ok := !strings.Contains(strings.ToLower(output), strings.ToLower(a.Value))
		return AssertionResult{Type: a.Type, Passed: ok, Detail: fmt.Sprintf("not_contains %q", a.Value)}

	case "exact":
		ok := strings.TrimSpace(output) == strings.TrimSpace(a.Value)
		return AssertionResult{Type: a.Type, Passed: ok, Detail: fmt.Sprintf("exact %q", a.Value)}

	case "regex":
		re, err := regexp.Compile(a.Value)
		if err != nil {
			return AssertionResult{Type: a.Type, Passed: false, Detail: fmt.Sprintf("invalid regex: %v", err)}
		}
		ok := re.MatchString(output)
		return AssertionResult{Type: a.Type, Passed: ok, Detail: fmt.Sprintf("regex /%s/", a.Value)}

	case "json_valid":
		var js any
		err := json.Unmarshal([]byte(ExtractJSON(output)), &js)
		return AssertionResult{Type: a.Type, Passed: err == nil, Detail: "valid JSON payload"}

	case "json_keys":
		var obj map[string]any
		if err := json.Unmarshal([]byte(ExtractJSON(output)), &obj); err != nil {
			return AssertionResult{Type: a.Type, Passed: false, Detail: "output is not a JSON object"}
		}
		var missing []string
		for _, k := range a.Values {
			if _, exists := obj[k]; !exists {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			return AssertionResult{Type: a.Type, Passed: false, Detail: fmt.Sprintf("missing JSON keys: %s", strings.Join(missing, ", "))}
		}
		return AssertionResult{Type: a.Type, Passed: true, Detail: fmt.Sprintf("all JSON keys present (%d)", len(a.Values))}

	case "max_latency_ms":
		ok := latencyMs <= a.Max
		return AssertionResult{Type: a.Type, Passed: ok, Detail: fmt.Sprintf("latency %.1fms <= %.1fms", latencyMs, a.Max)}

	case "max_tokens":
		ok := float64(outputTokens) <= a.Max
		return AssertionResult{Type: a.Type, Passed: ok, Detail: fmt.Sprintf("tokens %d <= %.0f", outputTokens, a.Max)}

	default:
		return AssertionResult{Type: a.Type, Passed: false, Detail: fmt.Sprintf("unknown assertion type %q", a.Type)}
	}
}
