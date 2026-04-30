package handler

import (
	"context"
	"errors"
	"time"

	"hash-gocode/internal/hasher"
	"hash-gocode/internal/models"
)

const (
	// MaxIterations defines the maximum allowed iterations to prevent excessive execution time
	MaxIterations = 1000000
	// MinIterations defines the minimum required iterations
	MinIterations = 1
)

// BenchmarkHandler handles Lambda requests for CPU-intensive hash benchmarking.
// This follows the Single Responsibility Principle (SRP) by focusing only
// on request handling, validation, and response construction.
type BenchmarkHandler struct {
	hasher hasher.Hasher
}

// NewBenchmarkHandler creates a new instance of BenchmarkHandler.
// This follows the Dependency Inversion Principle (DIP) by depending on
// the Hasher interface rather than a concrete implementation.
func NewBenchmarkHandler(h hasher.Hasher) *BenchmarkHandler {
	return &BenchmarkHandler{
		hasher: h,
	}
}

// Handle processes the benchmark request and returns a response.
// It validates input, measures execution time, and constructs the response.
// This is the Lambda handler function signature compatible with AWS Lambda Go SDK.
func (h *BenchmarkHandler) Handle(ctx context.Context, request models.BenchmarkRequest) (models.BenchmarkResponse, error) {
	// Validate iterations range
	if request.Iterations < MinIterations {
		return models.BenchmarkResponse{}, errors.New("iterations must be at least 1")
	}
	
	if request.Iterations > MaxIterations {
		return models.BenchmarkResponse{}, errors.New("iterations cannot exceed 1,000,000")
	}
	
	// Validate payload is not empty
	if request.Payload == "" {
		return models.BenchmarkResponse{}, errors.New("payload cannot be empty")
	}
	
	// Calculate payload size in bytes
	payloadBytes := len([]byte(request.Payload))
	
	// Measure execution time
	startTime := time.Now()
	
	// Compute SHA-256 hash with specified iterations
	sha256Hex := h.hasher.ComputeHash(request.Payload, request.Iterations)
	
	// Calculate duration in milliseconds
	durationMs := time.Since(startTime).Milliseconds()
	
	// Construct response
	response := models.BenchmarkResponse{
		Service:      "go-script",
		Iterations:   request.Iterations,
		PayloadBytes: payloadBytes,
		SHA256Hex:    sha256Hex,
		DurationMs:   durationMs,
	}
	
	return response, nil
}

