package main

import (
	"context"
	"math/rand/v2"
)

func generateEvent() UsageEvent {
	providers := [...]string{"openai", "anthropic", "gemini"}
	statuses := [...]uint16{200, 429, 500}

	return UsageEvent{
		UserID:       rand.Int64N(10000) + 1,
		Provider:     providers[rand.IntN(len(providers))],
		InputTokens:  rand.Int32N(4901) + 100,
		OutputTokens: rand.Int32N(1991) + 10,
		Duration:     rand.Int64N(4901) + 100,
		Status:       statuses[rand.IntN(len(statuses))],
	}
}

func GenerateEvents(ctx context.Context, count int) ([]UsageEvent, error) {
	if count < 0 {
		return []UsageEvent{}, ErrInvalidCount
	}

	events := make([]UsageEvent, 0, count)

	for i := range count {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		event := generateEvent()
		event.RequestID = generateRequestID(i, event.Provider, event.UserID)
		events = append(events, event)
	}

	return events, nil
}

func GenerateStats(
	ctx context.Context,
	count int,
) (Stats, error) {
	if count < 0 {
		return Stats{}, ErrInvalidCount
	}

	var stats StatsAccumulator

	for range count {
		if err := ctx.Err(); err != nil {
			return Stats{}, err
		}

		stats.Add(generateEvent())
	}

	return stats.Result(), nil
}

func CalculateStats(events []UsageEvent) Stats {
	var acc StatsAccumulator

	for _, event := range events {
		acc.Add(event)
	}

	return acc.Result()
}
