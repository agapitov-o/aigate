package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestGenerateEvents(t *testing.T) {
	counts := []struct {
		count int
		want  int
	}{
		{count: 5, want: 5},
		{count: 10, want: 10},
		{count: 1000, want: 1000},
		{count: 1, want: 1},
	}
	for idx := range counts {
		events, err := GenerateEvents(t.Context(), counts[idx].count)
		if err != nil {
			t.Fatalf("generate events: %v", err)
		}
		got := len(events)
		want := counts[idx].want
		if got != want {
			t.Errorf("want %d, got %d", want, got)
		}
	}

	events, err := GenerateEvents(t.Context(), 10_000)
	if err != nil {
		t.Fatalf("generate events: %v", err)
	}

	requestsMap := make(map[string]struct{})

	for i := range events {
		_, ok := requestsMap[events[i].RequestID]
		if ok {
			t.Errorf("want unique request ids, got duplicate %v", events[i].RequestID)
		} else {
			requestsMap[events[i].RequestID] = struct{}{}
		}

		if events[i].InputTokens < 100 || events[i].InputTokens > 5000 {
			t.Errorf("expect 100 <= InputTokens <= 5000, got %d", events[i].InputTokens)
		}

		if events[i].OutputTokens < 10 || events[i].OutputTokens > 2000 {
			t.Errorf("expect 10 <= OutputTokens <= 2000, got %d", events[i].OutputTokens)
		}

		if events[i].Duration < 100 || events[i].Duration > 5000 {
			t.Errorf("expect 100 <= Duration <= 5000, got %d", events[i].Duration)
		}

	}
}

func TestGenerateEventsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	events, err := GenerateEvents(ctx, 1000)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if len(events) != 0 {
		t.Errorf("expected 0 events, got %d", len(events))
	}
}

func TestCalculateStats(t *testing.T) {
	events := []UsageEvent{
		{
			RequestID:    "1",
			Provider:     "openai",
			Duration:     356,
			InputTokens:  100,
			OutputTokens: 120,
			Status:       200,
		},
		{
			RequestID:    "2",
			Provider:     "openai",
			Duration:     457,
			InputTokens:  25,
			OutputTokens: 120,
			Status:       200,
		},
		{
			RequestID:    "3",
			Provider:     "gemini",
			Duration:     1201,
			InputTokens:  25,
			OutputTokens: 160,
			Status:       500,
		},
		{
			RequestID:    "4",
			Provider:     "gemini",
			Duration:     4043,
			InputTokens:  50,
			OutputTokens: 100,
			Status:       429,
		},
		{
			RequestID:    "5",
			Provider:     "anthropic",
			Duration:     609,
			InputTokens:  100,
			OutputTokens: 120,
			Status:       500,
		},
	}

	wantStats := Stats{
		TotalRequests:      5,
		SuccessfulRequests: 2,
		FailedRequests:     3,
		TotalInputTokens:   300,
		TotalOutputTokens:  620,
		AverageDurationMs:  1333.2,
		Providers: Providers{
			OpenAI:    2,
			Gemini:    2,
			Anthropic: 1,
		},
	}

	gotStats := CalculateStats(events)

	if gotStats != wantStats {
		t.Errorf("want %v, got %v", wantStats, gotStats)
	}

	gotEmptyStats := CalculateStats([]UsageEvent{})
	wantEmptyStats := Stats{}

	if gotEmptyStats != wantEmptyStats {
		t.Errorf("want %v, got %v", wantEmptyStats, gotEmptyStats)
	}

}

func TestHealthHandler(t *testing.T) {
	router := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	var resp HealthResponse

	err := json.NewDecoder(res.Body).Decode(&resp)
	if err != nil {
		t.Fatal("responce decoding failed :", err)
	}

	if resp.Status != "ok" {
		t.Errorf("want status = ok, got status = %v", resp.Status)
	}
}

func TestEventsDefault(t *testing.T) {
	router := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	gotContentType := res.Header.Get("Content-Type")
	if gotContentType != "application/json" {
		t.Errorf("want 'application/json', got %v", gotContentType)
	}

	var events []UsageEvent

	err := json.NewDecoder(res.Body).Decode(&events)
	if err != nil {
		t.Fatal("responce decoding failed :", err)
	}

	if len(events) != 100 {
		t.Errorf("want 100 default events, got %d", len(events))
	}
}

func TestStatsDefault(t *testing.T) {
	router := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	var stats Stats

	err := json.NewDecoder(res.Body).Decode(&stats)
	if err != nil {
		t.Fatal("responce decoding failed :", err)
	}

	if stats.TotalRequests != 100 {
		t.Errorf("want 100 default events, got %d", stats.TotalRequests)
	}
}

func TestEventsStatuses(t *testing.T) {
	tt := []struct {
		count      int
		statusCode int
	}{
		{
			count:      0,
			statusCode: 400,
		},
		{
			count:      -1,
			statusCode: 400,
		},
		{
			count:      1,
			statusCode: 200,
		},
		{
			count:      10000,
			statusCode: 200,
		},
		{
			count:      10001,
			statusCode: 400,
		},
	}

	for _, test := range tt {
		t.Run(fmt.Sprintf("test for count = %d", test.count), func(t *testing.T) {
			query := fmt.Sprintf("/events?count=%d", test.count)
			router := NewRouter()

			req := httptest.NewRequest(http.MethodGet, query, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != test.statusCode {
				t.Errorf("want status code %d, got %d", test.statusCode, rec.Code)
			}
		})
	}
}

func TestInvalidCount(t *testing.T) {
	router := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/events?count=hundred", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("want status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestInvalidMethod(t *testing.T) {
	router := NewRouter()

	req := httptest.NewRequest(http.MethodPost, "/events", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("want status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestPprofOnMainAPI(t *testing.T) {
	router := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/debug/pprof", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("want status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	router := NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Body.Len() != 0 {
		t.Errorf("want 0 bytes in response body, got %d", rec.Body.Len())
		t.Errorf("body: %v", rec.Body.String())
	}
}

func funcName(fn any) string {
	pc := reflect.ValueOf(fn).Pointer()
	full := runtime.FuncForPC(pc).Name()
	if i := strings.LastIndex(full, "."); i != -1 {
		return full[i+1:]
	}
	return full
}

func TestRequestID(t *testing.T) {
	tests := []struct {
		index    int64
		provider string
		userID   int64
		result   string
	}{
		{
			index:    0,
			provider: "openai",
			userID:   1,
			result:   "0-openai-1",
		},
		{
			index:    123,
			provider: "anthropic",
			userID:   9876,
			result:   "123-anthropic-9876",
		},
		{
			index:    999,
			provider: "gemini",
			userID:   10000,
			result:   "999-gemini-10000",
		},
		{
			index:    9999,
			provider: "anthropic",
			userID:   9999,
			result:   "9999-anthropic-9999",
		},
	}

	functions := []func(int, string, int64) string{
		RequestIDFmt, RequestIDConcat, RequestIDBuilder, RequestIDBytes, generateRequestID,
	}

	for _, f := range functions {
		t.Run(funcName(f), func(t *testing.T) {
			for _, tt := range tests {
				got := f(int(tt.index), tt.provider, tt.userID)
				want := tt.result
				if want != got {
					t.Errorf("want %v, got %v", want, got)
				}
			}
		})
	}
}

func TestEmptyAccumulator(t *testing.T) {
	var emptyAcc StatsAccumulator

	got := emptyAcc.Result()
	want := Stats{}
	if got != want {
		t.Errorf("want %v, got %v", want, got)
	}
}

func TestOneEvent(t *testing.T) {
	var acc StatsAccumulator
	event := UsageEvent{
		RequestID:    "5",
		Provider:     "anthropic",
		Duration:     609,
		InputTokens:  100,
		OutputTokens: 120,
		Status:       500,
	}

	acc.Add(event)

	got := acc.Result()
	if got.TotalRequests != 1 {
		t.Errorf("want 1 event, got %d", got.TotalRequests)
	}
}

func TestAccumulator(t *testing.T) {
	events := []UsageEvent{
		{
			RequestID:    "1",
			Provider:     "openai",
			Duration:     356,
			InputTokens:  100,
			OutputTokens: 120,
			Status:       200,
		},
		{
			RequestID:    "2",
			Provider:     "openai",
			Duration:     457,
			InputTokens:  25,
			OutputTokens: 120,
			Status:       200,
		},
		{
			RequestID:    "3",
			Provider:     "gemini",
			Duration:     1201,
			InputTokens:  25,
			OutputTokens: 160,
			Status:       500,
		},
		{
			RequestID:    "4",
			Provider:     "gemini",
			Duration:     4043,
			InputTokens:  50,
			OutputTokens: 100,
			Status:       429,
		},
		{
			RequestID:    "5",
			Provider:     "anthropic",
			Duration:     609,
			InputTokens:  100,
			OutputTokens: 120,
			Status:       500,
		},
	}

	wantStats := Stats{
		TotalRequests:      5,
		SuccessfulRequests: 2,
		FailedRequests:     3,
		TotalInputTokens:   300,
		TotalOutputTokens:  620,
		AverageDurationMs:  1333.2,
		Providers: Providers{
			OpenAI:    2,
			Gemini:    2,
			Anthropic: 1,
		},
	}

	var acc StatsAccumulator

	for _, event := range events {
		acc.Add(event)
	}

	first := acc.Result()

	if wantStats != first {
		t.Errorf("want %v, got %v", wantStats, first)
	}

	second := acc.Result()

	if first != second {
		t.Errorf("want %v, got %v", wantStats, second)
	}

	acc.Add(UsageEvent{
		RequestID:    "6",
		Provider:     "anthropic",
		Duration:     609,
		InputTokens:  100,
		OutputTokens: 120,
		Status:       500,
	})

	wantThird := Stats{
		TotalRequests:      6,
		SuccessfulRequests: 2,
		FailedRequests:     4,
		TotalInputTokens:   400,
		TotalOutputTokens:  740,
		AverageDurationMs:  1212.5,
		Providers: Providers{
			OpenAI:    2,
			Gemini:    2,
			Anthropic: 2,
		},
	}

	third := acc.Result()
	if wantThird != third {
		t.Errorf("want %v, got %v", wantThird, third)
	}
}

func TestStatsCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	stats, err := GenerateStats(ctx, 1000)
	if err == nil {
		t.Errorf("want error on canceled context, got %v", err)
	}

	want := Stats{}

	if stats != want {
		t.Errorf("want %v, got %v", want, stats)
	}
}
