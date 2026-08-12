---
created: 2026-06-11
tags: [projects, ai-infra, gateway, llm, system-design, portfolio]
status: planning
---

# 🚀 LLM Gateway — Semantic Cache + Advanced Routing

> Build a production-grade reverse proxy for LLM APIs with smart routing, semantic caching, rate limiting, circuit breakers, and cost tracking.

**Parent track:** [[../ai-system-design-portfolio|AI System Design Portfolio Track]]  
**Code scaffold:** `/home/reyori/Projects/llm-gateway`  
**Est. time:** 3-4 weeks (full-time evenings/weekends)  
**Difficulty:** Advanced - system design + applied AI  
**Portfolio value:** Very high - covers production AI infra that every company deploying LLMs needs

---

## 📋 Table of Contents

- [Why This Project](#-why-this-project)
- [What You'll Learn](#-what-youll-learn)
- [System Architecture](#-system-architecture)
- [Tech Stack](#-tech-stack)
- [Project Structure](#-project-structure)
- [Getting Started](#-getting-started)
- [Phase 1 — Core Reverse Proxy](#phase-1--core-reverse-proxy)
- [Phase 2 — Rate Limiting + Request Routing](#phase-2--rate-limiting--request-routing)
- [Phase 3 — Semantic Cache](#phase-3--semantic-cache)
- [Phase 4 — Circuit Breaker + Retry + Observability](#phase-4--circuit-breaker--retry--observability)
- [Phase 5 — Dashboard + Cost Tracking](#phase-5--dashboard--cost-tracking)
- [Deployment](#-deployment)
- [Testing Strategy](#-testing-strategy)
- [Interview Talking Points](#-interview-talking-points)
- [Stretch Goals](#-stretch-goals)
- [Reference Architecture Diagram](#-reference-architecture)

---

## 🎯 Why This Project

Every company that deploys LLMs in production eventually builds an internal gateway. It's the **critical infrastructure layer** between application code and model providers. By building one yourself, you:

- **Demonstrate you understand production AI infra** — not just "calling an API"
- **Learn distributed systems patterns** in a concrete, hands-on way
- **Build a genuinely reusable artifact** — you can use this for future projects
- **Have deep system design answers** for interviews (every big tech company asks about gateway/rate-limiter/caching design)

Existing solutions (Portkey, LiteLLM, Helicone) are either closed-source SaaS or heavy. A lightweight, self-hosted gateway is a clear gap.

---

## 🧠 What You'll Learn

### System Design
| Concept | How the project teaches it |
|---|---|
| **Reverse proxy architecture** | Forward requests to multiple upstream providers, middleware pipeline pattern |
| **Rate limiting algorithms** | Token bucket, sliding window, distributed rate limiting with Redis |
| **Caching strategies** | Write-through, TTL-based eviction, LRU, semantic invalidation |
| **Circuit breaker pattern** | Track failure rates, trip circuits, half-open probing |
| **Queue-based load levelling** | Request queuing under high concurrency |
| **Observability** | Metrics, structured logging, tracing, health endpoints |
| **Graceful degradation** | Fallback chains, degraded responses under load |

### AI Engineering
| Concept | How the project teaches it |
|---|---|
| **Semantic caching** | Embedding-based query similarity, cosine similarity search |
| **Provider abstraction** | Unified interface across OpenAI, Anthropic, Gemini, local models |
| **Cost-aware routing** | Token accounting, per-model cost estimation, budget enforcement |
| **Prompt management** | Template versioning, variable injection, prompt validation |
| **Streaming proxy** | Forwarding SSE streams without buffering |

---

## 🏗 System Architecture

```mermaid
graph TB
    Client[Client App / SDK] --> LB[Load Balancer]

    subgraph "LLM Gateway"
        LB --> GW[Gateway Entrypoint<br/>HTTP Server :8080]

        GW --> Auth[Auth Middleware<br/>API Key Validation]
        Auth --> RateL[Rate Limiter<br/>Sliding Window / Token Bucket]
        RateL --> Router[Request Router<br/>Model Selection + Fallback]

        Router --> Cache[Semantic Cache<br/>Embedding + Sim Search]
        Cache -->|Cache HIT| CacheReturn[Return Cached Response]
        Cache -->|Cache MISS| CB[Circuit Breaker]

        CB --> Retry[Retry Handler<br/>Exponential Backoff]
        Retry --> Provider1[OpenAI API]
        Retry --> Provider2[Anthropic API]
        Retry --> Provider3[Gemini / Local]

        Provider1 & Provider2 --> StreamHandler[Stream Handler<br/>SSE Forwarding]
        StreamHandler --> ResponseTransform[Response Transform<br/>Cost Logging + Token Count]
        ResponseTransform --> Client
    end

    subgraph "Storage & Observability"
        Redis[(Redis<br/>Rate Limit + Cache Index)]
        VectorDB[(Vector Store<br/>pgvector / Qdrant)]
        Postgres[(Postgres<br/>Usage Logs + Config)]
        Prometheus[Prometheus<br/>Metrics]
        Grafana[Grafana<br/>Dashboard]
    end

    RateL -.-> Redis
    Cache -.-> VectorDB
    Cache -.-> Redis
    Router -.-> Postgres
    ResponseTransform -.-> Postgres
    GW -.-> Prometheus
    Prometheus -.-> Grafana
```

### Data Flow (Request Lifecycle)

```
Client Request
    │
    ▼
┌────────────────────────────────────────────────┐
│ 1. Auth Middleware                              │
│    Validate API key, extract user_id           │
└────────────────────────────────────────────────┘
    │
    ▼
┌────────────────────────────────────────────────┐
│ 2. Rate Limiter                                │
│    Check Redis: user_id + model combo          │
│    → 429 if exceeded                           │
└────────────────────────────────────────────────┘
    │
    ▼
┌────────────────────────────────────────────────┐
│ 3. Request Router                              │
│    Select model based on:                      │
│    - Requested model in prompt                 │
│    - Routing rules (cost, latency, fallback)   │
│    - User tier (pro gets GPT-4, free gets 3.5) │
└────────────────────────────────────────────────┘
    │
    ▼
┌────────────────────────────────────────────────┐
│ 4. Semantic Cache                              │
│    Generate embedding of (prompt + system)     │
│    Search for similar cached responses         │
│    → Return if similarity > threshold          │
└────────────────────────────────────────────────┘
    │
    ▼
┌────────────────────────────────────────────────┐
│ 5. Circuit Breaker                             │
│    Check provider health                       │
│    → Trip if error rate > threshold            │
│    → Route to fallback provider                │
└────────────────────────────────────────────────┘
    │
    ▼
┌────────────────────────────────────────────────┐
│ 6. Provider Call + Retry                       │
│    Call upstream, retry on 429/5xx             │
│    Forward streaming response                  │
└────────────────────────────────────────────────┘
    │
    ▼
┌────────────────────────────────────────────────┐
│ 7. Post-Processing                             │
│    Count tokens, log usage, store cost         │
│    Cache response (async)                      │
│    Emit metrics to Prometheus                  │
└────────────────────────────────────────────────┘
    │
    ▼
    Response to Client
```

---

## 🛠 Tech Stack

| Component | Choice | Why |
|---|---|---|
| **Language** | **Go** | Best for gateway/infra — fast, low GC, excellent HTTP/stdlib, single binary deploy. _Alternative: Python (FastAPI) if Go is unfamiliar — trade throughput for faster prototyping._ |
| **HTTP Framework** | `chi` or `net/http` | chi is lightweight, composable middleware. Stdlib is fine too. |
| **Rate Limiting** | Redis + LUA scripts | Atomic operations, distributed, fast. |
| **Semantic Cache** | `pgvector` (Postgres) or Qdrant | pgvector = fewer moving parts; Qdrant = purpose-built. Start with pgvector. |
| **Embeddings** | OpenAI `text-embedding-3-small` | Cheap, fast, 1536-dim. Or `mxbai-embed-large` via Ollama (free, local). |
| **Cache Store** | Redis (TTL, fast lookups) + Postgres (persistence) | Two-tier: hot cache in Redis, warm in Postgres. |
| **Metrics** | Prometheus + Grafana | Industry standard observability stack. |
| **Config** | YAML | Human-readable, version-controllable. |
| **Deployment** | Docker Compose (dev), K8s manifests (prod) | Shows containerization chops. |
| **Client** | cURL / OpenAPI (Swagger) | Test + document the API. |

### Why Go over Python for this project?

| Factor | Go | Python |
|---|---|---|
| Throughput | 50K+ req/s per instance | ~5K req/s (with async) |
| Latency | <1ms middleware overhead | 5-20ms overhead |
| Deployment | 5MB static binary | Need Python runtime + venv |
| Concurrency | Goroutines (cheap) | Async (good but heavier) |
| Learning value | Differentiates you | More comfortable |

**If Go is new:** use Go. The gateway is the perfect size to learn Go on — small enough to finish, deep enough to learn goroutines, `net/http`, interfaces, and testing.

---

## 📁 Project Structure

```
llm-gateway/
├── cmd/
│   └── gateway/
│       └── main.go              # Entry point
├── internal/
│   ├── server/
│   │   ├── server.go            # HTTP server setup, routes
│   │   └── middleware.go         # Middleware pipeline
│   ├── auth/
│   │   └── apikey.go            # API key validation
│   ├── ratelimit/
│   │   ├── limiter.go            # Rate limiter interface
│   │   ├── token_bucket.go       # Token bucket implementation
│   │   └── sliding_window.go     # Sliding window implementation
│   ├── router/
│   │   ├── router.go             # Request router
│   │   ├── rules.go              # Routing rules engine
│   │   └── provider.go           # Provider abstraction
│   ├── cache/
│   │   ├── cache.go              # Cache interface
│   │   ├── semantic.go           # Semantic cache (embed + search)
│   │   ├── memory.go             # In-memory LRU (fast hot cache)
│   │   └── redis.go              # Redis-backed cache
│   ├── circuitbreaker/
│   │   └── breaker.go            # Circuit breaker
│   ├── retry/
│   │   └── retry.go              # Retry with backoff
│   ├── provider/
│   │   ├── provider.go           # Provider interface
│   │   ├── openai.go             # OpenAI provider
│   │   ├── anthropic.go          # Anthropic provider
│   │   └── ollama.go             # Local/Ollama provider
│   ├── streaming/
│   │   └── stream.go             # SSE stream forwarding
│   ├── cost/
│   │   └── tracker.go            # Token/cost tracking
│   ├── config/
│   │   └── config.go             # Config loading
│   └── metrics/
│       └── metrics.go            # Prometheus metrics
├── pkg/
│   └── types/
│       └── types.go              # Shared types
├── config/
│   ├── config.yaml               # Main config
│   └── config.example.yaml       # Example with docs
├── db/
│   ├── migrations/
│   │   └── 001_initial.sql       # Schema
│   └── seed.sql                  # Test data
├── docker-compose.yml            # Local dev environment
├── Dockerfile                    # Multi-stage build
├── Makefile                      # Common commands
├── go.mod
├── go.sum
├── README.md
└── tests/
    ├── integration/
    │   └── gateway_test.go
    └── fixtures/
        └── responses/            # Mock responses
```

---

## 🚦 Getting Started

### Prerequisites

```bash
# Install Go 1.22+
go version

# Docker + Compose for Redis, Postgres, etc.
docker --version

# (Optional) Ollama for local embeddings
ollama --version
```

### Scaffold the Project

```bash
mkdir llm-gateway && cd llm-gateway
go mod init github.com/dhairya-rathod/llm-gateway

# Install dependencies
go get github.com/go-chi/chi/v5
go get github.com/redis/go-redis/v9
go get github.com/lib/pq
go get github.com/prometheus/client_golang/prometheus
go get github.com/rs/zerolog/log
go get golang.org/x/time/rate
gopkg.in/yaml.v3
```

### Minimal MVP (Week 1 Aim)

The absolute minimum to get running on day 1:

```go
// cmd/gateway/main.go — minimal reverse proxy
package main

import (
    "log"
    "net/http"
    "net/http/httputil"
    "net/url"
)

func main() {
    target, _ := url.Parse("https://api.openai.com")
    proxy := httputil.NewSingleHostReverseProxy(target)

    http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
        // Forward API key from gateway config, not client
        r.Host = target.Host
        r.URL.Host = target.Host
        r.URL.Scheme = target.Scheme
        proxy.ServeHTTP(w, r)
    })

    log.Println("Gateway starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Test it:

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"gpt-4","messages":[{"role":"user","content":"Hello"}]}'
```

> **Goal for Day 1:** A running gateway that proxies to OpenAI from a single endpoint.

---

## 📐 Phase 1 — Core Reverse Proxy (Week 1)

### 1.1 Middleware Pipeline

Build a composable middleware chain. In Go with chi:

```go
r := chi.NewRouter()

// Order matters — each middleware wraps the next
r.Use(middleware.RequestID)      // Unique request ID
r.Use(middleware.RealIP)         // Client IP
r.Use(middleware.Logger)         // Structured request logging
r.Use(middleware.Recoverer)      // Panic recovery
r.Use(middleware.Timeout(30*time.Second))

r.Use(authMiddleware)            // Your API key validation
r.Use(rateLimitMiddleware)       // Your rate limiter

r.Post("/v1/chat/completions", handleChatCompletions)
r.Post("/v1/embeddings", handleEmbeddings)
r.Get("/health", healthHandler)
```

### 1.2 Provider Abstraction

Define a common interface so every provider (OpenAI, Anthropic, Ollama) exposes the same contract:

```go
// internal/provider/provider.go
type Provider interface {
    Name() string
    ChatCompletion(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
    ChatCompletionStream(ctx context.Context, req *ChatRequest) (<-chan StreamEvent, error)
    ModelList() []string
    IsAvailable() bool
}
```

Implement for OpenAI, Anthropic, and a local Ollama provider. This decouples your routing logic from specific API formats.

### 1.3 Configuration-Driven

```yaml
# config/config.yaml
gateway:
  port: 8080
  log_level: info

auth:
  keys:
    - key: "sk-gw-abc123"
      user_id: "user-1"
      tier: "pro"
    - key: "sk-gw-def456"
      user_id: "user-2"
      tier: "free"

providers:
  openai:
    base_url: "https://api.openai.com"
    api_key: "${OPENAI_API_KEY}"   # Env var substitution
    models:
      - gpt-4
      - gpt-4-turbo
      - gpt-3.5-turbo
  anthropic:
    base_url: "https://api.anthropic.com"
    api_key: "${ANTHROPIC_API_KEY}"
    models:
      - claude-3-opus-20240229
      - claude-3-sonnet-20240229
  ollama:
    base_url: "http://localhost:11434"
    models:
      - llama3
      - mixtral

# Default routing rules (falls back down the list)
routing:
  rules:
    - model: gpt-4
      fallback: [claude-3-opus-20240229, gpt-3.5-turbo]
    - model: gpt-3.5-turbo
      fallback: [llama3]
```

**Design decision:** Use environment variables for secrets (`${OPENAI_API_KEY}`) — never commit keys.

### 1.4 Streaming Support

Most gateway tutorials skip streaming. This is where you differentiate.

When OpenAI returns a streaming response (SSE — Server-Sent Events), you must:
1. Read the upstream SSE stream
2. Forward each `data: {...}` chunk to the client
3. Handle backpressure — don't buffer entire response in memory
4. Support cancellation — if client disconnects, stop upstream call

```go
// internal/streaming/stream.go — simplified
func proxyStream(ctx context.Context, w http.ResponseWriter, upstreamResp *http.Response) {
    flusher, ok := w.(http.Flusher)
    if !ok {
        http.Error(w, "streaming not supported", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")

    scanner := bufio.NewScanner(upstreamResp.Body)
    for scanner.Scan() {
        line := scanner.Text()

        // Forward the chunk
        fmt.Fprintf(w, "%s\n", line)
        flusher.Flush()

        // Cost tracking: count tokens on the final "usage" chunk
        if strings.HasPrefix(line, "data: ") && !strings.HasPrefix(line, "data: [DONE]") {
            trackStreamingUsage(line)  // Async increment
        }
    }
}
```

**Key insight:** When you cache a streaming response, you convert it to a non-streaming cached response. Store the merged content, replay it as SSE with a single chunk. Or, cache at the prompt level and replay the full response.

---

## ⚡ Phase 2 — Rate Limiting + Request Routing (Week 2)

### 2.1 Rate Limiting

**Token Bucket vs Sliding Window:**

| Algorithm | Pro | Con | Use Case |
|---|---|---|---|
| **Token Bucket** | Allows bursts, simple | Can exceed average over long windows | API rate limits (predictable) |
| **Sliding Window** | Precise, smooth | More complex, more Redis calls | Per-second limits |
| **Sliding Window Log** | Most accurate | Memory-heavy | Compliance/audit |

Implement **Sliding Window with Redis Sorted Sets** — best balance of accuracy and efficiency.

```go
// internal/ratelimit/sliding_window.go
type SlidingWindowLimiter struct {
    redis    *redis.Client
    maxReqs  int64         // Max requests per window
    windowMs int64         // Window size in milliseconds
    prefix   string        // Redis key prefix
}

func (l *SlidingWindowLimiter) Allow(key string) (bool, error) {
    now := time.Now().UnixMilli()
    windowStart := now - l.windowMs

    // Redis multi-key atomic operation via LUA script
    script := redis.NewScript(`
        -- Remove old entries
        redis.call("ZREMRANGEBYSCORE", KEYS[1], 0, ARGV[1])
        -- Count current entries
        local count = redis.call("ZCARD", KEYS[1])
        -- If under limit, add current request
        if count < tonumber(ARGV[2]) then
            redis.call("ZADD", KEYS[1], ARGV[3], ARGV[4])
            redis.call("EXPIRE", KEYS[1], ARGV[5])
            return 1
        end
        return 0
    `)
    result, err := script.Run(context.Background(), l.redis,
        []string{l.prefix + ":" + key},
        windowStart, l.maxReqs, now, uuid.New().String(), l.windowMs/1000+1,
    ).Int()
    return result == 1, err
}
```

**Rate limit key strategy:** `${user_id}:${model}:${provider}` — allows per-user per-model limits.

**Response headers (industry standard):**
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 73
X-RateLimit-Reset: 1718150400
Retry-After: 42
```

### 2.2 Request Routing

The router decides which provider + model handles each request.

**Routing strategies (implement each as a pluggable strategy):**

```go
// internal/router/router.go
type RouteStrategy interface {
    SelectModel(req *ChatRequest, user *User) (*RouteDecision, error)
}

// Strategy 1: Direct — user specifies model, we route
type DirectStrategy struct{}

// Strategy 2: Fallback — if model A fails, try B, then C
type FallbackStrategy struct {
    rules map[string][]string  // model -> fallback chain
}

// Strategy 3: Cost-aware — pick cheapest model that can handle the task
type CostAwareStrategy struct {
    budgets map[string]float64  // user_id -> monthly budget
}

// Strategy 4: Latency-based — prefer fastest provider
type LatencyAwareStrategy struct {
    providerLatency map[string]time.Duration  // rolling average
}
```

**Example routing rule evaluation:**

```yaml
routing:
  default_strategy: fallback

  user_overrides:
    user-1:
      strategy: cost_aware
      monthly_budget: 50.00
    user-2:
      strategy: direct
      default_model: gpt-3.5-turbo
      allow_upgrade: false   # Can't request gpt-4

  model_groups:
    cheap: [gpt-3.5-turbo, claude-3-haiku, llama3]
    medium: [gpt-4-turbo, claude-3-sonnet]
    expensive: [gpt-4, claude-3-opus]
```

### 2.3 Provider Health Checks

```go
// Health check loop — runs in background goroutine
func (p *ProviderPool) StartHealthChecks(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval)
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            for _, provider := range p.providers {
                healthy := provider.IsAvailable()  // Quick ping
                p.setHealth(provider.Name(), healthy)
            }
        }
    }
}

// Before routing, check health
func (r *Router) Route(req *ChatRequest) (*Provider, error) {
    for _, candidate := range req.FallbackChain {
        provider := r.providers[candidate]
        if provider != nil && r.health.IsHealthy(provider.Name()) {
            return provider, nil
        }
    }
    return nil, ErrAllProvidersUnavailable
}
```

---

## 🧠 Phase 3 — Semantic Cache (Week 2–3)

This is the crown jewel of the project. A well-designed semantic cache can reduce LLM costs by **40–60%** for many workloads (customer support, code generation, documentation queries).

### 3.1 How It Works

```
Request: "Explain how REST APIs work"
    │
    ▼
1. Generate embedding vector [0.023, -0.145, 0.678, ...]
    │
    ▼
2. Search vector DB: "find cached responses with similarity > 0.92"
    │
    ├─ Hit: "REST APIs are a set of architectural principles..."
    │   └─ Return cached response (cost: ~$0.0001, 5ms)
    │
    └─ Miss: no similar response found
        └─ Forward to LLM, cache result, return
```

### 3.2 Cache Interface

```go
// internal/cache/cache.go
type CacheEntry struct {
    Prompt          string    `json:"prompt"`
    SystemPrompt    string    `json:"system_prompt,omitempty"`
    Model           string    `json:"model"`
    Response        string    `json:"response"`
    Embedding       []float32 `json:"embedding,omitempty"`
    CreatedAt       time.Time `json:"created_at"`
    TTL             time.Duration `json:"ttl"`
    TokenCount      int       `json:"token_count"`
    SimilarityScore float64   `json:"-"`  // Not stored, computed at query time
}

type SemanticCache interface {
    Get(ctx context.Context, req *CacheRequest) (*CacheEntry, bool, error)
    Set(ctx context.Context, entry *CacheEntry) error
    Invalidate(ctx context.Context, prompt string) error
    Stats(ctx context.Context) (*CacheStats, error)
}
```

### 3.3 Embedding Generation

```go
// internal/cache/embeddings.go
type Embedder interface {
    Embed(ctx context.Context, text string) ([]float32, error)
    Dimensions() int
}

// OpenAI implementation
type OpenAIEmbedder struct {
    client  *openai.Client
    model   string  // text-embedding-3-small
}

func (e *OpenAIEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
    resp, err := e.client.CreateEmbedding(ctx, &openai.EmbeddingRequest{
        Model: openai.NewModel(e.model),
        Input: openai.NewStringInput(text),
    })
    if err != nil {
        return nil, fmt.Errorf("embedding: %w", err)
    }
    return resp.Data[0].Embedding, nil
}

// Local fallback via Ollama (for development)
type OllamaEmbedder struct {
    baseURL string
    model   string  // mxbai-embed-large
}
```

**Design decision:** Use `text-embedding-3-small` (1536-dim, ~$0.00002/1K tokens). For local dev, fall back to Ollama's `mxbai-embed-large` so you can develop offline.

### 3.4 Similarity Search

```go
// internal/cache/similarity.go
func cosineSimilarity(a, b []float32) float64 {
    if len(a) != len(b) {
        return 0
    }
    var dot, normA, normB float64
    for i := range a {
        dot += float64(a[i]) * float64(b[i])
        normA += float64(a[i]) * float64(a[i])
        normB += float64(b[i]) * float64(b[i])
    }
    if normA == 0 || normB == 0 {
        return 0
    }
    return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
```

**Key parameters to tune:**

| Parameter | Default | Effect |
|---|---|---|
| `similarity_threshold` | 0.92 | Higher = fewer false positives, lower cache hit rate |
| `max_results` | 5 | How many candidates to evaluate per query |
| `ttl` | 1 hour | How long before re-requesting from LLM |
| `max_tokens_diff` | 500 | Reject cache candidates with very different response lengths |

### 3.5 Storage: pgvector

```sql
-- db/migrations/001_initial.sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE semantic_cache (
    id          BIGSERIAL PRIMARY KEY,
    prompt_hash TEXT NOT NULL,         -- SHA256 of (prompt + system prompt + model)
    prompt      TEXT NOT NULL,
    system_prompt TEXT,
    model       TEXT NOT NULL,
    response    TEXT NOT NULL,
    embedding   vector(1536) NOT NULL, -- pgvector column
    token_count INTEGER NOT NULL DEFAULT 0,
    hit_count   INTEGER NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    accessed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for similarity search
CREATE INDEX idx_semantic_cache_embedding
    ON semantic_cache
    USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);

-- Index for TTL-based eviction
CREATE INDEX idx_semantic_cache_accessed
    ON semantic_cache (accessed_at);

-- Index for exact-match fast path
CREATE UNIQUE INDEX idx_semantic_cache_hash
    ON semantic_cache (prompt_hash, model);
```

**Why pgvector over Qdrant/Pinecone?**
- **Fewer moving parts** — reuses your Postgres instance
- **Transactional** — cache + usage data in one DB
- **Free** — no SaaS costs
- **Good enough** — IVFFlat index handles 100K+ vectors easily
- You can always migrate to a dedicated vector DB later

### 3.6 Two-Tier Caching

```go
// Hot cache in Redis (fast, TTL-based, full response stored)
// Warm cache in Postgres (persistent, vector-searchable, larger)

func (c *CacheService) Get(ctx context.Context, req *CacheRequest) (*CacheEntry, bool, error) {
    // 1. Check Redis hot cache first (O(1) lookup by prompt_hash)
    if entry, ok := c.redisCache.Get(ctx, req.PromptHash()); ok {
        metrics.CacheHit("redis")
        return entry, true, nil
    }

    // 2. Embed and search pgvector
    embedding, err := c.embedder.Embed(ctx, req.NormalizedPrompt())
    if err != nil {
        return nil, false, fmt.Errorf("embed: %w", err)
    }

    // 3. Cosine similarity search
    candidates, err := c.pgvector.Search(ctx, embedding, c.threshold, c.maxResults)
    if err != nil {
        return nil, false, nil  // Degrade gracefully — don't block the request
    }

    if len(candidates) > 0 {
        best := candidates[0]
        // Populate Redis for future speed
        c.redisCache.Set(ctx, req.PromptHash(), best)
        metrics.CacheHit("pgvector")
        return best, true, nil
    }

    metrics.CacheMiss()
    return nil, false, nil
}
```

### 3.7 Cache Invalidation Strategy

Don't invalidate on every change — that defeats the purpose. Use a layered approach:

1. **TTL-based** — entries expire after N hours (configurable per model/task)
2. **Lazy eviction** — only evict when similarity search returns stale results (checked via response hash)
3. **Manual invalidation endpoint** — `POST /cache/invalidate` with a prompt pattern
4. **LRU eviction** — when cache reaches size limit, evict least recently accessed

---

## 🔧 Phase 4 — Circuit Breaker + Retry + Observability (Week 3)

### 4.1 Circuit Breaker

```go
// internal/circuitbreaker/breaker.go
type State int
const (
    StateClosed   State = iota  // Normal operation
    StateOpen                   // Failing — reject immediately
    StateHalfOpen               // Testing the waters
)

type CircuitBreaker struct {
    mu              sync.RWMutex
    state           State
    failureCount    int
    lastFailureTime time.Time
    config          CircuitBreakerConfig

    // Metrics
    totalCalls     atomic.Int64
    totalFailures  atomic.Int64
    totalRejects   atomic.Int64
}

type CircuitBreakerConfig struct {
    Threshold         int           // Failures before tripping
    RecoveryTimeout   time.Duration // Time before switching to half-open
    HalfOpenMaxCalls  int           // Successful calls needed to close
    CooldownPeriod    time.Duration // Min time between state transitions
}

func (cb *CircuitBreaker) Call(ctx context.Context, fn func(context.Context) (*Response, error)) (*Response, error) {
    if !cb.allowRequest() {
        cb.totalRejects.Add(1)
        return nil, ErrCircuitOpen
    }

    resp, err := fn(ctx)
    cb.recordResult(err == nil)
    if err != nil {
        return nil, err
    }
    return resp, nil
}
```

**Circuit breaker states visualized:**

```mermaid
stateDiagram-v2
    [*] --> Closed
    Closed --> Open: Failures > Threshold
    Open --> HalfOpen: RecoveryTimeout elapsed
    HalfOpen --> Closed: Success >= HalfOpenMaxCalls
    HalfOpen --> Open: Any failure
```

### 4.2 Retry with Exponential Backoff

```go
// internal/retry/retry.go
type RetryConfig struct {
    MaxAttempts     int           // Default: 3
    BaseDelay       time.Duration // Default: 1 second
    MaxDelay        time.Duration // Default: 30 seconds
    Jitter          float64       // Randomize delay by ±X% (default: 0.2)
    RetryableErrors []int         // HTTP status codes to retry (default: 429, 500, 502, 503)
}

func DoWithRetry[T any](ctx context.Context, config RetryConfig, fn func(context.Context) (T, error)) (T, error) {
    var lastErr error
    for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
        result, err := fn(ctx)
        if err == nil {
            return result, nil
        }

        lastErr = err
        if !isRetryable(err, config.RetryableErrors) {
            return result, err
        }

        if attempt < config.MaxAttempts {
            delay := calculateBackoff(attempt, config)
            select {
            case <-ctx.Done():
                return result, ctx.Err()
            case <-time.After(delay):
                // continue
            }
        }
    }
    var zero T
    return zero, fmt.Errorf("all %d retries failed: %w", config.MaxAttempts, lastErr)
}

func calculateBackoff(attempt int, config RetryConfig) time.Duration {
    delay := float64(config.BaseDelay) * math.Pow(2, float64(attempt-1))
    if delay > float64(config.MaxDelay) {
        delay = float64(config.MaxDelay)
    }
    // Add jitter
    jitter := 1.0 + (rand.Float64()*2-1)*config.Jitter
    return time.Duration(delay * jitter)
}
```

### 4.3 Prometheus Metrics

```go
// internal/metrics/metrics.go
var (
    RequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "llm_gateway_requests_total",
            Help: "Total requests processed",
        },
        []string{"model", "provider", "status", "cached"},
    )

    RequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "llm_gateway_request_duration_ms",
            Help:    "Request duration in milliseconds",
            Buckets: []float64{50, 100, 200, 500, 1000, 2000, 5000, 10000},
        },
        []string{"model", "provider"},
    )

    CacheHitRatio = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "llm_gateway_cache_hit_ratio",
            Help: "Cache hit ratio per model (0-1)",
        },
        []string{"model"},
    )

    CostTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "llm_gateway_cost_total_usd",
            Help: "Total cost accrued per user",
        },
        []string{"user_id", "model"},
    )

    CircuitBreakerState = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "llm_gateway_circuit_breaker_state",
            Help: "Circuit breaker state: 0=closed, 1=open, 2=half-open",
        },
        []string{"provider"},
    )
)
```

### 4.4 Structured Logging

```go
// Each request should emit ONE log line on completion (not per-middleware)
{
    "level": "info",
    "time": "2026-06-11T12:00:00Z",
    "request_id": "req-abc123",
    "method": "POST",
    "path": "/v1/chat/completions",
    "status": 200,
    "duration_ms": 1234,
    "user_id": "user-1",
    "model": "gpt-4",
    "provider": "openai",
    "cached": false,
    "prompt_tokens": 150,
    "completion_tokens": 230,
    "cost_usd": 0.0153,
    "cache_hit": false,
    "retry_attempt": 0,
    "circuit_breaker_state": "closed"
}
```

---

## 📊 Phase 5 — Dashboard + Cost Tracking (Week 3–4)

### 5.1 Grafana Dashboard

A basic Grafana dashboard with:

1. **Request volume** — total requests/min, per model, per user
2. **Latency** — p50/p95/p99 latency per provider
3. **Cache hit ratio** — overall + per model
4. **Error rate** — 4xx vs 5xx breakdown
5. **Cost burn rate** — $/hour, $/day, monthly projection
6. **Circuit breaker state** — per-provider health
7. **Rate limit hits** — 429 rate over time

Provision the dashboard as JSON (so it's version-controllable): `deploy/grafana/dashboards/llm-gateway.json`

### 5.2 Usage API Endpoints

Build a lightweight API for querying usage (no separate dashboard needed to be useful):

```go
// Internal/admin routes (localhost only or behind VPN)
r.Get("/admin/usage/today", handleTodayUsage)
r.Get("/admin/usage/user/{user_id}", handleUserUsage)
r.Get("/admin/cache/stats", handleCacheStats)
r.Get("/admin/health/providers", handleProviderHealth)
```

### 5.3 Cost Tracking Database

```sql
-- Usage log for billing + analytics
CREATE TABLE usage_logs (
    id              BIGSERIAL PRIMARY KEY,
    request_id      TEXT NOT NULL UNIQUE,
    user_id         TEXT NOT NULL,
    model           TEXT NOT NULL,
    provider        TEXT NOT NULL,
    prompt_tokens   INTEGER NOT NULL DEFAULT 0,
    completion_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens    INTEGER GENERATED ALWAYS AS (prompt_tokens + completion_tokens) STORED,
    cost_usd        NUMERIC(10,6) NOT NULL DEFAULT 0,
    cached          BOOLEAN NOT NULL DEFAULT FALSE,
    latency_ms      INTEGER NOT NULL DEFAULT 0,
    status_code     INTEGER NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_usage_user ON usage_logs (user_id, created_at DESC);
CREATE INDEX idx_usage_date ON usage_logs (created_at);

-- Monthly budget enforcement
CREATE TABLE user_budgets (
    user_id      TEXT PRIMARY KEY,
    monthly_budget NUMERIC(10,2) NOT NULL DEFAULT 0,
    current_spend NUMERIC(10,2) NOT NULL DEFAULT 0,
    budget_month TEXT NOT NULL,  -- '2026-06'
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

---

## 🐳 Deployment

### Docker Compose (Local Dev)

```yaml
# docker-compose.yml
version: "3.9"
services:
  postgres:
    image: pgvector/pgvector:pg16
    environment:
      POSTGRES_DB: llmgateway
      POSTGRES_PASSWORD: devpassword
    ports: ["5432:5432"]
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ./db/migrations:/docker-entrypoint-initdb.d

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]

  gateway:
    build: .
    ports: ["8080:8080"]
    environment:
      CONFIG_PATH: /app/config/config.yaml
      OPENAI_API_KEY: ${OPENAI_API_KEY}
      ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY}
    volumes:
      - ./config:/app/config
    depends_on:
      - postgres
      - redis

  prometheus:
    image: prom/prometheus
    ports: ["9090:9090"]
    volumes:
      - ./deploy/prometheus/prometheus.yml:/etc/prometheus/prometheus.yml

  grafana:
    image: grafana/grafana:latest
    ports: ["3000:3000"]
    environment:
      GF_SECURITY_ADMIN_PASSWORD: admin
    volumes:
      - ./deploy/grafana/dashboards:/etc/grafana/provisioning/dashboards
      - grafana-data:/var/lib/grafana

volumes:
  pgdata:
  grafana-data:
```

### Dockerfile (Multi-stage)

```dockerfile
# Dockerfile
FROM golang:1.22 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /gateway ./cmd/gateway

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /gateway /gateway
COPY config/config.yaml /app/config/config.yaml
EXPOSE 8080
ENTRYPOINT ["/gateway"]
```

---

## 🧪 Testing Strategy

### Unit Tests

```go
// internal/ratelimit/limiter_test.go
func TestSlidingWindowLimiter(t *testing.T) {
    // Use miniredis for testing without a real Redis
    mr := miniredis.RunT(t)
    limiter := NewSlidingWindowLimiter(redis.NewClient(&redis.Options{
        Addr: mr.Addr(),
    }), 10, 1000) // 10 req/sec

    for i := 0; i < 10; i++ {
        allowed, _ := limiter.Allow("test-user:gpt-4")
        assert.True(t, allowed, "request %d should be allowed", i+1)
    }

    // 11th request should be denied
    allowed, _ := limiter.Allow("test-user:gpt-4")
    assert.False(t, allowed)
}
```

### Integration Tests

```go
// tests/integration/gateway_test.go
func TestGateway_EndToEnd(t *testing.T) {
    // Start gateway with test config
    // Mock upstream LLM (simple HTTP server returning fixed responses)
    // Test:
    //   1. Basic proxy works
    //   2. Rate limiting returns 429
    //   3. Semantic cache returns cached response
    //   4. Circuit breaker falls back
    //   5. Invalid API key returns 401
}
```

### Load Testing (k6)

```javascript
// tests/load/benchmark.js
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    stages: [
        { duration: '30s', target: 20 },  // Ramp up to 20 users
        { duration: '1m', target: 50 },   // Ramp to 50
        { duration: '30s', target: 0 },   // Ramp down
    ],
};

export default function() {
    const payload = JSON.stringify({
        model: 'gpt-3.5-turbo',
        messages: [{ role: 'user', content: 'Hello, world!' }],
    });

    const res = http.post('http://localhost:8080/v1/chat/completions', payload, {
        headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer sk-gw-abc123',
        },
    });

    check(res, {
        'status is 200': (r) => r.status === 200,
        'response time < 200ms': (r) => r.timings.duration < 200,
    });
}
```

---

## 🗣 Interview Talking Points

When discussing this project in interviews, these are the angles that will impress:

### System Design Questions

**"Tell me about a system you designed."**
> "I built an LLM gateway — a reverse proxy that sits between application code and LLM providers. It handles rate limiting, semantic caching, circuit breaking, and cost-aware routing. The key design decision was separating the middleware pipeline so each concern (auth, rate limit, routing, cache, circuit breaker) is independently testable and swappable."

**"How would you design a rate limiter?"**
> "I implemented sliding window with Redis sorted sets. It gives precise control over per-user per-model limits. The Redis LUA script makes the check-and-increment operation atomic. I also exposed standard rate limit headers so clients can back off intelligently."

**"How did you reduce LLM costs?"**
> "Semantic cache was the biggest win — we generate embeddings for each request and check cosine similarity against cached responses. For customer support and code gen workloads, we saw 40-60% cache hit rates. We use a two-tier cache: fast Redis for exact matches and pgvector for similarity search."

### Design Decisions to Defend

| Decision | Trade-off | Why You Chose It |
|---|---|---|
| **Go over Python** | Development speed vs throughput | Throughput matters for a proxy; single binary deploy is simpler |
| **pgvector over Qdrant** | Scalability vs operational simplicity | Fewer services to manage at this scale; pgvector handles 100K+ vectors |
| **Sliding window over token bucket** | Complexity vs precision | For per-user billing fairness, precision matters |
| **Two-tier cache** | Memory usage vs speed | Hot cache in Redis (microseconds), warm in Postgres; best of both |

### "What would you improve?"

> *This is a golden chance to show growth mindset. Have 2-3 concrete answers ready:*
> - "Add WebSocket support for streaming real-time"
> - "Implement A/B testing between models — route 10% of traffic to a new model and compare quality"
> - "Add a 'request replay' feature — capture failed requests and replay them after fixing the issue"
> - "Multi-region deployment with global rate limiting via CRDT-based counters"

---

## 🚀 Stretch Goals

If you finish early or want to go deeper:

1. **OpenTelemetry tracing** — trace a request through the entire middleware pipeline
2. **Prompt template library** — store, version, and serve prompt templates
3. **A/B testing support** — split traffic between model versions, log comparison data
4. **Guardrails** — content filtering, PII masking, prompt injection detection
5. **Admin UI** — web UI for viewing usage, managing keys, adjusting routing rules
6. **Multi-region deployment** — global rate limiting with conflict-free resolution
7. **Plugin system** — hot-reloadable middleware written in WebAssembly

---

## 📚 Reference Architecture

```mermaid
graph LR
    subgraph "Clients"
        A[App 1]
        B[App 2]
        C[CLI Tool]
    end

    subgraph "LLM Gateway"
        direction TB
        GW[Gateway Server :8080]
        MW[Middlware Pipeline]
        RT[Request Router]
        SC[Semantic Cache]
        CB[Circuit Breaker]
    end

    subgraph "Backends"
        OAI[OpenAI]
        ANT[Anthropic]
        OLL[Ollama/Local]
    end

    subgraph "Storage"
        PG[(Postgres + pgvector)]
        RD[(Redis)]
    end

    A & B & C --> GW
    GW --> MW
    MW --> RT
    RT --> SC
    SC --> CB
    CB --> OAI
    CB --> ANT
    CB --> OLL
    SC -.-> PG
    SC -.-> RD
    RT -.-> PG

    style OAI fill:#96f,color:#fff
    style ANT fill:#f96,color:#fff
    style OLL fill:#6f9,color:#fff
```

---

## ✅ Success Criteria

You're done when you can:

- [ ] Run the gateway locally with Docker Compose
- [ ] Send a chat completion request through it (proxied to OpenAI)
- [ ] Rate limit denies requests beyond the configured limit
- [ ] Semantic cache returns cached response for similar prompts (demonstrate with cURL)
- [ ] Circuit breaker trips when a provider is down, falls back gracefully
- [ ] Metrics flowing into Prometheus + visible on a Grafana dashboard
- [ ] Cost tracking records each request's token usage + cost
- [ ] Streaming responses work end-to-end
- [ ] Configuration change (adding a provider/route) without code changes
- [ ] Load test shows 500+ req/s on modest hardware

---

## 📝 Notes

- **Start small.** Get the MVP proxy working in one evening. Add features incrementally.
- **Each phase is independently testable.** Don't move to Phase 2 until Phase 1 has passing tests.
- **The semantic cache is the showstopper.** Spend extra time making it work well — it's the most impressive feature in interviews.
- **Don't over-engineer the config system.** YAML with env var substitution is fine.
- **Use `httptest` in Go** — mock upstream servers for fast, reliable tests without real API calls.
- **Commit early and often.** Every working feature = a commit. Your GitHub graph should show consistent progress.

---

*Next action: Move this from `/planning` to `/in-progress` in the vault once you've chosen a language and scaffolded the project.*
