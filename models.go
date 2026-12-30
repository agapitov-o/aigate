package main

type UsageEvent struct {
	RequestID    string `json:"request_id"`
	Provider     string `json:"provider"`
	UserID       int64  `json:"user_id"`
	Duration     int64  `json:"duration"`
	InputTokens  int32  `json:"input_tokens"`
	OutputTokens int32  `json:"output_tokens"`
	Status       uint16 `json:"status"`
	IsStreaming  bool   `json:"is_streaming"`
	Cached       bool   `json:"cached"`
}

type Providers struct {
	OpenAI    int32 `json:"openai"`
	Anthropic int32 `json:"anthropic"`
	Gemini    int32 `json:"gemini"`
}

type Stats struct {
	TotalRequests      int64     `json:"total_requests"`
	SuccessfulRequests int32     `json:"successful_requests"`
	FailedRequests     int32     `json:"failed_requests"`
	TotalInputTokens   int64     `json:"total_input_tokens"`
	TotalOutputTokens  int64     `json:"total_output_tokens"`
	AverageDurationMs  float64   `json:"average_duration_ms"`
	Providers          Providers `json:"providers"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
