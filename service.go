package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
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
			RequestID:    generateRequestID(i, provider, userID),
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

func RequestIDFmt(
	index int,
	provider string,
	userID int64,
) string {
	return fmt.Sprintf("%d-%v-%d", index, provider, userID)
}

func RequestIDConcat(
	index int,
	provider string,
	userID int64,
) string {
	return strconv.Itoa(index) +
		"-" +
		provider +
		"-" +
		strconv.FormatInt(userID, 10)
}

func RequestIDBuilder(
	index int,
	provider string,
	userID int64,
) string {
	var builder strings.Builder

	builder.Grow(32)

	builder.WriteString(strconv.Itoa(index))
	builder.WriteByte('-')
	builder.WriteString(provider)
	builder.WriteByte('-')
	builder.WriteString(strconv.FormatInt(userID, 10))

	return builder.String()
}

func RequestIDBytes(
	index int,
	provider string,
	userID int64,
) string {
	var buf [64]byte

	data := buf[:0]

	data = strconv.AppendInt(data, int64(index), 10)
	data = append(data, '-')
	data = append(data, provider...)
	data = append(data, '-')
	data = strconv.AppendInt(data, userID, 10)

	return string(data)
}
