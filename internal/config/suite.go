package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type ProviderConfig struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"` // "openai", "ollama", "mock"
	BaseURL     string  `json:"base_url,omitempty"`
	Model       string  `json:"model"`
	APIKeyEnv   string  `json:"api_key_env,omitempty"`
	Temperature float64 `json:"temperature,omitempty"`
	CostInPerM  float64 `json:"cost_in_per_1m,omitempty"`
	CostOutPerM float64 `json:"cost_out_per_1m,omitempty"`
}

type Assertion struct {
	Type   string   `json:"type"` // contains, not_contains, regex, json_valid, json_keys, max_latency_ms, max_tokens, exact
	Value  string   `json:"value,omitempty"`
	Values []string `json:"values,omitempty"`
	Max    float64  `json:"max,omitempty"`
	Weight float64  `json:"weight,omitempty"`
}

type TestCase struct {
	ID         string      `json:"id"`
	Prompt     string      `json:"prompt"`
	System     string      `json:"system,omitempty"`
	Tags       []string    `json:"tags,omitempty"`
	Assertions []Assertion `json:"assertions"`
}

type Suite struct {
	Name          string           `json:"name"`
	Description   string           `json:"description,omitempty"`
	MinPassRate   float64          `json:"min_pass_rate,omitempty"`
	DefaultSystem string           `json:"default_system,omitempty"`
	Providers     []ProviderConfig `json:"providers"`
	Cases         []TestCase       `json:"cases"`
}

func LoadSuite(path string) (*Suite, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read suite %s: %w", path, err)
	}
	var s Suite
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("parse suite JSON: %w", err)
	}
	if len(s.Providers) == 0 {
		return nil, fmt.Errorf("suite must define at least one provider")
	}
	if len(s.Cases) == 0 {
		return nil, fmt.Errorf("suite must define at least one test case")
	}
	return &s, nil
}

func SampleSuite() *Suite {
	return &Suite{
		Name:          "AI Support & Structured Extraction Suite",
		Description:   "Regression suite comparing model accuracy, JSON reliability, latency, and token cost.",
		MinPassRate:   80.0,
		DefaultSystem: "You are a concise, accurate engineering assistant. Follow output formatting strictly.",
		Providers: []ProviderConfig{
			{Name: "mock-fast", Type: "mock", Model: "mock-flash-v1", CostInPerM: 0.15, CostOutPerM: 0.60},
			{Name: "mock-pro", Type: "mock", Model: "mock-pro-v1", CostInPerM: 2.50, CostOutPerM: 10.00},
		},
		Cases: []TestCase{
			{
				ID:     "json-extraction",
				Prompt: "Return a JSON object with keys status, language, and score for Go.",
				Tags:   []string{"json", "extraction"},
				Assertions: []Assertion{
					{Type: "json_valid"},
					{Type: "json_keys", Values: []string{"status", "language", "score"}},
					{Type: "max_latency_ms", Max: 2000},
				},
			},
			{
				ID:     "concise-definition",
				Prompt: "Explain Model Context Protocol (MCP) in one sentence mentioning tools.",
				Tags:   []string{"knowledge", "concise"},
				Assertions: []Assertion{
					{Type: "contains", Value: "MCP"},
					{Type: "contains", Value: "tools"},
					{Type: "not_contains", Value: "As an AI language model"},
					{Type: "max_tokens", Max: 120},
				},
			},
			{
				ID:     "regex-semver",
				Prompt: "Respond with the release version tag v1.2.0 only.",
				Tags:   []string{"format"},
				Assertions: []Assertion{
					{Type: "regex", Value: `v\d+\.\d+\.\d+`},
				},
			},
		},
	}
}
