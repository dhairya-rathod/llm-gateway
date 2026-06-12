# LLM Gateway

A production-grade reverse proxy for LLM APIs with semantic caching, rate limiting,
circuit breaking, and cost-aware routing.

## Quick Start

```bash
# Set your API key
export UPSTREAM_API_KEY="sk-your-openai-key"

# Run the gateway
make run

# Test it
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-3.5-turbo","messages":[{"role":"user","content":"Say hello"}]}'
```

## Features

- **Reverse Proxy** — forwards to OpenAI, Anthropic, Ollama through a single endpoint
- **Rate Limiting** — sliding window per-user per-model limits (Redis)
- **Semantic Cache** — embedding-based response caching (pgvector) — reduces costs 40-60%
- **Smart Routing** — fallback chains, cost-aware, latency-aware model selection
- **Circuit Breaker** — graceful degradation when providers fail
- **Cost Tracking** — per-request token accounting + budget enforcement
- **Observability** — Prometheus metrics + structured logging + Grafana dashboards

## Architecture

```
Client → Auth → Rate Limiter → Router → Semantic Cache → Circuit Breaker → Provider
                                                                              │
                                                                    OpenAI / Anthropic / Ollama
```

## Project Structure

```
cmd/gateway/          # Entry point
internal/             # Application packages
  auth/               # API key validation
  cache/              # Semantic + LRU caching
  circuitbreaker/     # Circuit breaker pattern
  config/             # YAML config loading
  cost/               # Token/cost tracking
  metrics/            # Prometheus metrics
  provider/           # Provider abstraction (OpenAI, Anthropic, Ollama)
  ratelimit/          # Sliding window rate limiter
  retry/              # Exponential backoff
  router/             # Request routing strategies
  server/             # HTTP server + middleware pipeline
  streaming/          # SSE stream forwarding
pkg/types/            # Shared types
config/               # YAML config files
db/migrations/        # Database schema
tests/                # Integration + load tests
deploy/               # Docker Compose + Prometheus + Grafana
```

## License

MIT
