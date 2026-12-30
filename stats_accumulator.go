package main

type StatsAccumulator struct {
	stats         Stats
	totalDuration int64
}

func (a *StatsAccumulator) Add(event UsageEvent) {
	a.stats.TotalRequests++
	a.stats.TotalInputTokens += int64(event.InputTokens)
	a.stats.TotalOutputTokens += int64(event.OutputTokens)

	a.totalDuration += event.Duration

	if event.Status == 200 {
		a.stats.SuccessfulRequests++
	} else {
		a.stats.FailedRequests++
	}

	switch event.Provider {
	case "openai":
		a.stats.Providers.OpenAI++
	case "gemini":
		a.stats.Providers.Gemini++
	case "anthropic":
		a.stats.Providers.Anthropic++
	}
}

func (a *StatsAccumulator) Result() Stats {
	result := a.stats

	if result.TotalRequests > 0 {
		result.AverageDurationMs =
			float64(a.totalDuration) /
				float64(result.TotalRequests)
	}

	return result
}
