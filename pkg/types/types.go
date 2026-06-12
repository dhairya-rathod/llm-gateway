package types

import "time"

// ChatRequest represents a standard chat completion request.
type ChatRequest struct {
	Model       string       `json:"model"`
	Messages    []Message    `json:"messages"`
	Temperature *float64     `json:"temperature,omitempty"`
	MaxTokens   *int         `json:"max_tokens,omitempty"`
	Stream      bool         `json:"stream,omitempty"`
	User        string       `json:"user,omitempty"`
}

// Message represents a single chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Name    string `json:"name,omitempty"`
}

// ChatResponse represents a standard chat completion response.
type ChatResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   *Usage   `json:"usage,omitempty"`
}

// Choice represents a single completion choice.
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage tracks token counts.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// RouteDecision is the result of the routing strategy.
type RouteDecision struct {
	Provider string
	Model    string
	Strategy string
}

// CacheEntry represents a cached response with metadata.
type CacheEntry struct {
	PromptHash      string    `json:"prompt_hash"`
	Prompt          string    `json:"prompt"`
	SystemPrompt    string    `json:"system_prompt,omitempty"`
	Model           string    `json:"model"`
	Response        string    `json:"response"`
	Embedding       []float32 `json:"embedding,omitempty"`
	TokenCount      int       `json:"token_count"`
	HitCount        int       `json:"hit_count"`
	SimilarityScore float64   `json:"similarity_score"`
	CreatedAt       time.Time `json:"created_at"`
	AccessedAt      time.Time `json:"accessed_at"`
}

// CacheStats tracks cache performance metrics.
type CacheStats struct {
	TotalRequests int64   `json:"total_requests"`
	Hits          int64   `json:"hits"`
	Misses        int64   `json:"misses"`
	HitRatio      float64 `json:"hit_ratio"`
	Size          int     `json:"size"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
}

// UsageRecord is a single cost/usage log entry.
type UsageRecord struct {
	RequestID        string    `json:"request_id"`
	UserID           string    `json:"user_id"`
	Model            string    `json:"model"`
	Provider         string    `json:"provider"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTokens int       `json:"completion_tokens"`
	CostUSD          float64   `json:"cost_usd"`
	Cached           bool      `json:"cached"`
	LatencyMs        int       `json:"latency_ms"`
	StatusCode       int       `json:"status_code"`
	CreatedAt        time.Time `json:"created_at"`
}
