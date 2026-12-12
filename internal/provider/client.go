package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Caddinsk/prompt-eval/internal/config"
)

type Response struct {
	Text         string  `json:"text"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	LatencyMs    float64 `json:"latency_ms"`
	CostUSD      float64 `json:"cost_usd"`
}

type Client interface {
	Complete(ctx context.Context, systemPrompt, userPrompt string) (Response, error)
}

func NewClient(cfg config.ProviderConfig, timeout time.Duration) (Client, error) {
	switch strings.ToLower(cfg.Type) {
	case "mock":
		return &MockClient{cfg: cfg}, nil
	case "openai", "ollama", "openrouter", "gemini":
		base := cfg.BaseURL
		if base == "" {
			switch strings.ToLower(cfg.Type) {
			case "ollama":
				base = "http://localhost:11434/v1/chat/completions"
			case "openrouter":
				base = "https://openrouter.ai/api/v1/chat/completions"
			case "gemini":
				base = "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions"
			default:
				base = "https://api.openai.com/v1/chat/completions"
			}
		}
		apiKey := ""
		if cfg.APIKeyEnv != "" {
			apiKey = os.Getenv(cfg.APIKeyEnv)
		}
		return &OpenAICompatClient{
			cfg:     cfg,
			baseURL: base,
			apiKey:  apiKey,
			http:    &http.Client{Timeout: timeout},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported provider type %q", cfg.Type)
	}
}

func computeCost(cfg config.ProviderConfig, inTok, outTok int) float64 {
	return (float64(inTok)/1e6)*cfg.CostInPerM + (float64(outTok)/1e6)*cfg.CostOutPerM
}

// OpenAICompatClient works with OpenAI, OpenRouter, Gemini OpenAI-compat, and local Ollama.
type OpenAICompatClient struct {
	cfg     config.ProviderConfig
	baseURL string
	apiKey  string
	http    *http.Client
}

func (c *OpenAICompatClient) Complete(ctx context.Context, systemPrompt, userPrompt string) (Response, error) {
	msgs := make([]map[string]string, 0, 2)
	if strings.TrimSpace(systemPrompt) != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": systemPrompt})
	}
	msgs = append(msgs, map[string]string{"role": "user", "content": userPrompt})

	payload := map[string]any{
		"model":       c.cfg.Model,
		"messages":    msgs,
		"temperature": c.cfg.Temperature,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Response{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(body))
	if err != nil {
		return Response{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	latency := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{}, err
	}
	if resp.StatusCode >= 400 {
		return Response{}, fmt.Errorf("provider HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Response{}, fmt.Errorf("decode provider response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return Response{}, fmt.Errorf("provider returned empty choices")
	}

	text := parsed.Choices[0].Message.Content
	inTok := parsed.Usage.PromptTokens
	outTok := parsed.Usage.CompletionTokens
	if inTok == 0 {
		inTok = (len(systemPrompt) + len(userPrompt) + 3) / 4
	}
	if outTok == 0 {
		outTok = (len(text) + 3) / 4
	}

	return Response{
		Text:         text,
		InputTokens:  inTok,
		OutputTokens: outTok,
		LatencyMs:    latency,
		CostUSD:      computeCost(c.cfg, inTok, outTok),
	}, nil
}

// MockClient provides deterministic local responses for offline testing and CI demos.
type MockClient struct {
	cfg config.ProviderConfig
}

func (m *MockClient) Complete(_ context.Context, systemPrompt, userPrompt string) (Response, error) {
	lower := strings.ToLower(userPrompt)
	var text string
	switch {
	case strings.Contains(lower, "json"):
		text = `{"status":"ok","language":"Go","score":98}`
	case strings.Contains(lower, "mcp"):
		text = "MCP (Model Context Protocol) standardizes how AI models connect to external tools and data sources."
	case strings.Contains(lower, "v1.2.0") || strings.Contains(lower, "version"):
		text = "v1.2.0"
	default:
		text = fmt.Sprintf("[%s] Concise deterministic answer for: %s", m.cfg.Model, userPrompt)
	}
	inTok := (len(systemPrompt) + len(userPrompt) + 3) / 4
	outTok := (len(text) + 3) / 4
	lat := 18.5
	if strings.Contains(strings.ToLower(m.cfg.Name), "pro") {
		lat = 42.0
	}
	return Response{
		Text:         text,
		InputTokens:  inTok,
		OutputTokens: outTok,
		LatencyMs:    lat,
		CostUSD:      computeCost(m.cfg, inTok, outTok),
	}, nil
}
