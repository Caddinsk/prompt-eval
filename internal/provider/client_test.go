package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Caddinsk/prompt-eval/internal/config"
)

func TestOpenAICompatClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": `{"ok":true}`}},
			},
			"usage": map[string]int{"prompt_tokens": 120, "completion_tokens": 30},
		})
	}))
	defer srv.Close()

	cfg := config.ProviderConfig{
		Name:        "local-test",
		Type:        "openai",
		BaseURL:     srv.URL,
		Model:       "gpt-4o-mini",
		CostInPerM:  0.15,
		CostOutPerM: 0.60,
	}
	cli, err := NewClient(cfg, 2*time.Second)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	resp, err := cli.Complete(context.Background(), "sys", "Return JSON")
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if resp.Text != `{"ok":true}` || resp.InputTokens != 120 || resp.OutputTokens != 30 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}
