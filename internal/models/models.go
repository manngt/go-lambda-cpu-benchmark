package models

// BenchmarkRequest represents the input parameters for the CPU benchmark
type BenchmarkRequest struct {
	Iterations int    `json:"iterations"`
	Payload    string `json:"payload"`
}

// BenchmarkResponse represents the output of the benchmark execution
type BenchmarkResponse struct {
	Service      string `json:"service"`
	Iterations   int    `json:"iterations"`
	PayloadBytes int    `json:"payloadBytes"`
	SHA256Hex    string `json:"sha256Hex"`
	DurationMs   int64  `json:"durationMs"`
}
