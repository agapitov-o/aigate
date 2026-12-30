package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

var globalEvents []UsageEvent
var requestIDSink string

const count = 1000

func BenchmarkGenerateEvents(b *testing.B) {
	var err error

	b.ReportAllocs()
	for b.Loop() {
		globalEvents, err = GenerateEvents(context.Background(), count)
		if err != nil {
			b.Log("error occured", err)
		}
	}
}

func BenchmarkCalculateStats(b *testing.B) {
	events, err := GenerateEvents(context.Background(), count)
	if err != nil {
		b.Log("error occured", err)
	}

	b.ReportAllocs()
	for b.Loop() {
		_ = CalculateStats(events)
	}
}

func BenchmarkStatsHandler(b *testing.B) {
	router := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/stats?count=1000", nil)

	b.ReportAllocs()

	for b.Loop() {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			b.Log("got status ", rec.Code)
		}
	}
}

func BenchmarkRequestIDFmt(b *testing.B) {
	index := 735
	provider := "anthropic"
	userID := int64(9876)

	b.ReportAllocs()

	for b.Loop() {
		requestIDSink = RequestIDFmt(index, provider, userID)
	}
}

func BenchmarkRequestIDConcat(b *testing.B) {
	index := 735
	provider := "anthropic"
	userID := int64(9876)

	b.ReportAllocs()

	for b.Loop() {
		requestIDSink = RequestIDConcat(index, provider, userID)
	}
}

func BenchmarkRequestIDBuilder(b *testing.B) {
	index := 735
	provider := "anthropic"
	userID := int64(9876)

	b.ReportAllocs()

	for b.Loop() {
		requestIDSink = RequestIDBuilder(index, provider, userID)
	}
}

func BenchmarkRequestIDBytes(b *testing.B) {
	index := 735
	provider := "anthropic"
	userID := int64(9876)

	b.ReportAllocs()

	for b.Loop() {
		requestIDSink = RequestIDBytes(index, provider, userID)
	}
}

func BenchmarkRequestIDFmtDynamic(b *testing.B) {
	providers := [...]string{
		"openai",
		"anthropic",
		"gemini",
	}

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		requestIDSink = RequestIDFmt(
			i%1000,
			providers[i%3],
			int64(i%10000+1),
		)
	}
}

func BenchmarkRequestIDBytesDynamic(b *testing.B) {
	providers := [...]string{
		"openai",
		"anthropic",
		"gemini",
	}

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		requestIDSink = RequestIDBytes(
			i%1000,
			providers[i%3],
			int64(i%10000+1),
		)
	}
}
