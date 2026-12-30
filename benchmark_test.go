package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

var globalEvents []UsageEvent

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

	for b.Loop() {
		_ = CalculateStats(events)
	}
}

func BenchmarkStatsHandler(b *testing.B) {
	router := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/stats?count=1000", nil)

	for b.Loop() {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			b.Log("got status ", rec.Code)
		}
	}
}
