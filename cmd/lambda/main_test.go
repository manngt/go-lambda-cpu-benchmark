package main

import (
    "context"
    "encoding/json"
    "fmt"
    "testing"

    "hash-gocode/internal/handler"
    "hash-gocode/internal/hasher"
    "hash-gocode/internal/models"
)

func TestBenchmarkHandler(t *testing.T) {
    // Initialize dependencies
    h := hasher.NewConcurrentSHA256Hasher()
    benchmarkHandler := handler.NewBenchmarkHandler(h)

    // Test cases
    tests := []struct {
        name       string
        request    models.BenchmarkRequest
        expectErr  bool
    }{
        {
            name: "Valid small workload",
            request: models.BenchmarkRequest{
                Iterations: 1000,
                Payload:    "test-payload",
            },
            expectErr: false,
        },
        {
            name: "Valid large workload",
            request: models.BenchmarkRequest{
                Iterations: 100000,
                Payload:    "large-test-payload-string",
            },
            expectErr: false,
        },
        {
            name: "Valid maximum workload",
            request: models.BenchmarkRequest{
                Iterations: 1000000,
                Payload:    "max-test-payload",
            },
            expectErr: false,
        },
        {
            name: "Invalid - iterations too high",
            request: models.BenchmarkRequest{
                Iterations: 2000000,
                Payload:    "test",
            },
            expectErr: true,
        },
        {
            name: "Invalid - empty payload",
            request: models.BenchmarkRequest{
                Iterations: 1000,
                Payload:    "",
            },
            expectErr: true,
        },
        {
            name: "Invalid - zero iterations",
            request: models.BenchmarkRequest{
                Iterations: 0,
                Payload:    "test",
            },
            expectErr: true,
        },
        {
            name: "Invalid - negative iterations",
            request: models.BenchmarkRequest{
                Iterations: -100,
                Payload:    "test",
            },
            expectErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ctx := context.Background()
            response, err := benchmarkHandler.Handle(ctx, tt.request)

            if tt.expectErr {
                if err == nil {
                    t.Errorf("Expected error but got none")
                } else {
                    t.Logf("Got expected error: %v", err)
                }
            } else {
                if err != nil {
                    t.Errorf("Unexpected error: %v", err)
                } else {
                    jsonResponse, _ := json.MarshalIndent(response, "", "  ")
                    fmt.Printf("\nResponse for %s:\n%s\n", tt.name, jsonResponse)
                    
                    // Validate response fields
                    if response.Service != "go-script" {
                        t.Errorf("Expected service='go-script', got '%s'", response.Service)
                    }
                    if response.Iterations != tt.request.Iterations {
                        t.Errorf("Expected iterations=%d, got %d", tt.request.Iterations, response.Iterations)
                    }
                    if response.DurationMs < 0 {
                        t.Errorf("Expected durationMs > 0, got %d", response.DurationMs)
                    }
                    if response.SHA256Hex == "" {
                        t.Errorf("Expected non-empty SHA256Hex")
                    }
                    if len(response.SHA256Hex) != 64 {
                        t.Errorf("Expected SHA256Hex length 64, got %d", len(response.SHA256Hex))
                    }
                    if response.PayloadBytes != len([]byte(tt.request.Payload)) {
                        t.Errorf("Expected payloadBytes=%d, got %d", len([]byte(tt.request.Payload)), response.PayloadBytes)
                    }
                }
            }
        })
    }
}

func BenchmarkSmallWorkload(b *testing.B) {
    h := hasher.NewConcurrentSHA256Hasher()
    benchmarkHandler := handler.NewBenchmarkHandler(h)
    ctx := context.Background()
    
    request := models.BenchmarkRequest{
        Iterations: 1000,
        Payload:    "benchmark-payload",
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = benchmarkHandler.Handle(ctx, request)
    }
}

func BenchmarkMediumWorkload(b *testing.B) {
    h := hasher.NewConcurrentSHA256Hasher()
    benchmarkHandler := handler.NewBenchmarkHandler(h)
    ctx := context.Background()
    
    request := models.BenchmarkRequest{
        Iterations: 10000,
        Payload:    "benchmark-payload",
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = benchmarkHandler.Handle(ctx, request)
    }
}

func BenchmarkLargeWorkload(b *testing.B) {
    h := hasher.NewConcurrentSHA256Hasher()
    benchmarkHandler := handler.NewBenchmarkHandler(h)
    ctx := context.Background()
    
    request := models.BenchmarkRequest{
        Iterations: 100000,
        Payload:    "benchmark-payload",
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = benchmarkHandler.Handle(ctx, request)
    }
}