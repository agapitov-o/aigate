package main

import (
	"context"
	"fmt"
	"math/rand/v2"
)

func GenerateEvents(ctx context.Context, count int) ([]UsageEvent, error) {
	providers := [...]string{"openai", "anthropic", "gemini"}
	statuses := [...]uint16{200, 429, 500}

	if count < 0 {
		return []UsageEvent{}, ErrInvalidCount
	}

	events := make([]UsageEvent, 0, count)

	for i := range count {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		provider := providers[rand.IntN(len(providers))]
		input := rand.Int32N(4901) + 100
		output := rand.Int32N(1991) + 10
		duration := rand.Int64N(4901) + 100
		status := statuses[rand.IntN(len(statuses))]
		userID := rand.Int64N(10000) + 1

		events = append(events, UsageEvent{
			RequestID:    fmt.Sprintf("%d-%v-%d", i, provider, userID),
			Provider:     provider,
			UserID:       userID,
			Duration:     duration,
			InputTokens:  input,
			OutputTokens: output,
			Status:       status,
		})
	}

	return events, nil
}

func CalculateStats(events []UsageEvent) Stats {

	if len(events) == 0 {
		return Stats{}
	}

	stats := Stats{
		TotalRequests: int64(len(events)),
	}

	var accDuration int64

	for _, event := range events {
		stats.TotalInputTokens += int64(event.InputTokens)
		stats.TotalOutputTokens += int64(event.OutputTokens)
		accDuration += event.Duration

		if event.Status == 200 {
			stats.SuccessfulRequests++
		} else {
			stats.FailedRequests++
		}

		switch event.Provider {
		case "openai":
			stats.Providers.OpenAI++
		case "anthropic":
			stats.Providers.Anthropic++
		case "gemini":
			stats.Providers.Gemini++
		}
	}

	stats.AverageDurationMs = float64(accDuration) / float64(len(events))
	return stats
}
