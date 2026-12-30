package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

var ErrInvalidCount = errors.New("invalid count parameter was received")

func handleGenerationError(
	w http.ResponseWriter,
	err error,
) {
	switch {
	case errors.Is(err, context.Canceled):
		return

	case errors.Is(err, context.DeadlineExceeded):
		http.Error(
			w,
			"request deadline exceeded",
			http.StatusServiceUnavailable,
		)

	default:
		log.Printf("generate events: %v", err)

		http.Error(
			w,
			"internal server error",
			http.StatusInternalServerError,
		)
	}
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	resp := HealthResponse{
		Status: "ok",
	}

	writeJSON(w, resp)
}

const (
	defaultCount = 100
	maxCount     = 10_000
)

func parseCount(r *http.Request) (int, error) {
	raw := r.URL.Query().Get("count")

	if raw == "" {
		return defaultCount, nil
	}

	count, err := strconv.Atoi(raw)
	if err != nil || count < 1 || count > maxCount {
		return 0, ErrInvalidCount
	}

	return count, nil
}

func eventsHandler(w http.ResponseWriter, r *http.Request) {
	count, err := parseCount(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	events, err := GenerateEvents(r.Context(), count)
	if err != nil {
		handleGenerationError(w, err)
		return
	}

	writeJSON(w, events)
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	count, err := parseCount(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	events, err := GenerateEvents(r.Context(), count)
	if err != nil {
		handleGenerationError(w, err)
		return
	}

	stats := CalculateStats(events)

	writeJSON(w, stats)
}
