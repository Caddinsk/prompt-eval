<p align="center">
  <img src="assets/banner.svg" width="100%" alt="prompt-eval Banner" />
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.22+-00D4FF?style=for-the-badge&labelColor=0D0D12" />
  <img alt="Zero Dependencies" src="https://img.shields.io/badge/Dependencies-Zero-2DD4BF?style=for-the-badge&labelColor=0D0D12" />
  <img alt="License" src="https://img.shields.io/badge/License-MIT-FFFFFF?style=for-the-badge&labelColor=0D0D12" />
</p>

---

## 🇺🇸 Overview / 🇧🇷 Visão Geral

**prompt-eval** is a blazing-fast, single-binary **LLM Prompt Regression Testing, Model Benchmark & CI Gate CLI** written in pure Go (zero external dependencies).  
Compare **OpenAI, Gemini, OpenRouter, and local Ollama** side-by-side with worker-pool concurrency, weighted assertions, p50/p95 latency tracking, token cost estimation, and interactive **Dark Noir HTML + GitHub PR Markdown reports**.

> 🇧🇷 **CI/CD e Benchmark de Prompts & Modelos LLM em binário único Go** — evite regressões ao alterar prompts ou trocar de modelo (`GPT-4o` → `Gemini` → `Ollama`). Gera **relatório HTML Dark Noir interativo**, tabela Markdown para PRs no GitHub e retorna *exit code* para barrar regressões no CI.

---

## ✨ Features
- **Multi-Provider Side-by-Side Matrix:** Benchmark OpenAI, OpenRouter, Gemini (OpenAI-compat), Ollama local, and deterministic `mock` providers in one suite.
- **8 Weighted Assertions:** `json_valid`, `json_keys`, `contains`, `not_contains`, `regex`, `exact`, `max_latency_ms`, `max_tokens`.
- **Concurrent Worker Pool:** Runs test matrices in parallel with goroutines and calculates **p50 / p95 latency**, pass rates, weighted scores, and estimated USD cost.
- **Interactive Noir HTML Report + GitHub Markdown:** Filter passed/failed cases in a self-contained HTML file or post clean Markdown summaries in GitHub Actions.
- **CI Quality Gates:** Fails with exit code `2` if overall pass rate drops below `min_pass_rate`.

---

## 🚀 Quick Start

```bash
# Build single binary
go build -o prompt-eval ./cmd/prompt-eval

# Generate starter suite
./prompt-eval init evals.json

# Run example benchmark & generate Noir HTML + Markdown + JSON reports
./prompt-eval -suite examples/evals.json -html report.html -md summary.md -json results.json
```

### Example Provider Config (OpenAI / Gemini / Ollama)
```json
{
  "providers": [
    { "name": "gpt-4o-mini", "type": "openai", "model": "gpt-4o-mini", "api_key_env": "OPENAI_API_KEY", "cost_in_per_1m": 0.15, "cost_out_per_1m": 0.60 },
    { "name": "gemini-flash", "type": "gemini", "model": "gemini-2.5-flash", "api_key_env": "GEMINI_API_KEY", "cost_in_per_1m": 0.15, "cost_out_per_1m": 0.60 },
    { "name": "ollama-local", "type": "ollama", "model": "llama3.2", "cost_in_per_1m": 0, "cost_out_per_1m": 0 }
  ]
}
```

### GitHub Actions Integration
```yaml
- name: Run Prompt Regression Gate
  run: ./prompt-eval -suite evals.json -md $GITHUB_STEP_SUMMARY
```

## 🧪 Tests
```bash
go test -race -v ./...
```

## License
MIT — Copyright (c) 2026 Caddinsk.
