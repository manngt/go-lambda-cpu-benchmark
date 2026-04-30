# Hash GoCode - CPU-Intensive SHA-256 Benchmark for AWS Lambda

A Go-based AWS Lambda function that performs CPU-intensive SHA-256 hashing operations using concurrent worker pools. Designed for performance testing, load simulation, and benchmarking CPU-bound workloads.

## Features

- **Concurrent Processing**: Utilizes goroutines with worker pool pattern to maximize multi-core CPU utilization
- **SOLID Principles**: Clean architecture with interfaces, dependency injection, and separation of concerns
- **Input Validation**: Enforces iteration limits (1 - 1,000,000) and payload requirements
- **Performance Metrics**: Returns execution duration in milliseconds and detailed hash information

## Architecture

The project follows Object-Oriented Programming principles with SOLID design:

- **Hasher Interface** (`internal/hasher/`): Defines hash computation contract (Interface Segregation Principle)
- **ConcurrentSHA256Hasher**: Implements concurrent worker pool using `runtime.NumCPU()` for optimal parallelization
- **BenchmarkHandler** (`internal/handler/`): Handles request validation, timing, and response construction (Single Responsibility Principle)
- **Dependency Injection** (`cmd/lambda/main.go`): Wires dependencies at startup (Dependency Inversion Principle)

### Concurrency Model

The hasher distributes iterations across `N` workers (where N = CPU cores):
- Each worker processes `totalIterations / N` iterations independently
- Workers compute intermediate SHA-256 hashes in parallel
- Final hash is produced by combining all intermediate results
- Uses `sync.WaitGroup` for synchronization and channels for work distribution

## Request Format

```json
{
  "iterations": 100000,
  "payload": "your-test-payload-string"
}
```

### Parameters

- **iterations** (integer, required): Number of SHA-256 hashing iterations to perform
  - Minimum: 1
  - Maximum: 1,000,000
- **payload** (string, required): Input string to hash repeatedly
  - Cannot be empty

## Response Format

```json
{
  "service": "go-script",
  "iterations": 100000,
  "payloadBytes": 24,
  "sha256Hex": "a7ffc6f8bf1ed76651c14756a061d662f580ff4de43b49fa82d80a4b80f8434a",
  "durationMs": 1250
}
```

### Response Fields

- **service**: Always returns `"go-script"` to identify the service
- **iterations**: Echo of the requested iteration count
- **payloadBytes**: Size of the payload in bytes
- **sha256Hex**: Final SHA-256 hash result in hexadecimal format
- **durationMs**: Execution duration in milliseconds (integer)

## Error Responses

The Lambda returns errors for invalid inputs:

- `iterations < 1`: "iterations must be at least 1"
- `iterations > 1,000,000`: "iterations cannot exceed 1,000,000"
- Empty `payload`: "payload cannot be empty"

## Building

Requires Go 1.21 or higher.

```bash
# Install dependencies
go mod download

# Build for AWS Lambda (Linux AMD64)
GOOS=linux GOARCH=amd64 go build -o bootstrap cmd/lambda/main.go

# Create deployment package
zip lambda-function.zip bootstrap
```

## Deployment with Terraform

This function is designed to be deployed using Terraform. The IaC developer should configure:

### Lambda Configuration

- **Runtime**: `provided.al2` (Go custom runtime) or `go1.x`
- **Handler**: `bootstrap` (for custom runtime) or `main` (for go1.x)
- **Memory**: Recommended 3,538 MB (allocates 2 vCPUs for optimal concurrent performance)
- **Timeout**: 60-90 seconds (to accommodate 1M iterations)
- **Architecture**: x86_64

### Example Terraform Resource Attributes

```hcl
resource "aws_lambda_function" "hash_benchmark" {
  filename         = "lambda-function.zip"
  function_name    = "hash-gocode-benchmark"
  role            = aws_iam_role.lambda_role.arn
  handler         = "bootstrap"
  runtime         = "provided.al2"
  memory_size     = 3538
  timeout         = 90
  architectures   = ["x86_64"]
}
```

### IAM Permissions

Minimal Lambda execution role required:
- `logs:CreateLogGroup`
- `logs:CreateLogStream`
- `logs:PutLogEvents`

## Performance Characteristics

- **CPU-Bound**: Function is intentionally CPU-intensive with minimal I/O
- **Scalability**: Linear performance improvement with additional CPU cores
- **Typical Duration**: 
  - 100K iterations: ~100-200ms (2 vCPUs)
  - 1M iterations: ~1-2 seconds (2 vCPUs)

## Project Structure

```
hash-gocode/
├── cmd/
│   └── lambda/
│       └── main.go              # Lambda entry point
├── internal/
│   ├── models/
│   │   └── models.go            # Request/Response structs
│   ├── hasher/
│   │   └── hasher.go            # Hasher interface & implementation
│   └── handler/
│       └── handler.go           # Lambda handler with validation
├── go.mod                        # Go module definition
└── README.md                     # This file
```

## Testing Locally

### Prerequisites

Requires Go 1.21 or higher installed.

```bash
# Install dependencies
go mod download
```

### Option 1: Run Go Tests (Recommended)

The project includes comprehensive unit tests in ./cmd/lambda/`main_test.go`:

```bash
# Run all tests with verbose output
go test -v ./cmd/lambda/

# Run only unit tests
go test -v -run TestBenchmarkHandler ./cmd/lambda/

# Run benchmarks
go test -v -bench=. -benchmem ./cmd/lambda/

# Run specific benchmark
go test -v -bench=BenchmarkSmallWorkload ./cmd/lambda/
```

**Expected Test Output:**

```
=== RUN   TestBenchmarkHandler
=== RUN   TestBenchmarkHandler/Valid_small_workload

Response for Valid small workload:
{
  "service": "go-script",
  "iterations": 1000,
  "payloadBytes": 12,
  "sha256Hex": "4120c8c9bf0a6d58a64c619a3fc8f7cbd49f7055eeff45e2d44d18673babc43b",
  "durationMs": 0
}
=== RUN   TestBenchmarkHandler/Valid_large_workload

Response for Valid large workload:
{
  "service": "go-script",
  "iterations": 100000,
  "payloadBytes": 25,
  "sha256Hex": "0105bc1d235bb794c5ed632e93d624fbaa9e31e03d5470c7d62e724b52a7d474",
  "durationMs": 1
}
--- PASS: TestBenchmarkHandler (0.02s)
    --- PASS: TestBenchmarkHandler/Valid_small_workload (0.00s)
    --- PASS: TestBenchmarkHandler/Valid_large_workload (0.00s)
    --- PASS: TestBenchmarkHandler/Valid_maximum_workload (0.01s)
PASS
```

### Option 2: Create Standalone Test Program

Create `cmd/test/main.go`:

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"hash-gocode/internal/handler"
	"hash-gocode/internal/hasher"
	"hash-gocode/internal/models"
)

func main() {
	// Initialize handler
	h := hasher.NewConcurrentSHA256Hasher()
	benchmarkHandler := handler.NewBenchmarkHandler(h)

	// Example request
	request := models.BenchmarkRequest{
		Iterations: 10000,
		Payload:    "test-payload-for-local-testing",
	}

	// Override with command-line args if provided
	if len(os.Args) > 1 {
		fmt.Sscanf(os.Args[1], "%d", &request.Iterations)
	}
	if len(os.Args) > 2 {
		request.Payload = os.Args[2]
	}

	fmt.Printf("Testing with:\n")
	fmt.Printf("  Iterations: %d\n", request.Iterations)
	fmt.Printf("  Payload: %s\n\n", request.Payload)

	// Execute
	ctx := context.Background()
	response, err := benchmarkHandler.Handle(ctx, request)

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}

	// Print response
	fmt.Printf("✅ Success!\n\n")
	jsonResponse, _ := json.MarshalIndent(response, "", "  ")
	fmt.Printf("Response:\n%s\n", jsonResponse)
}
```

Run the test program:

```bash
# Build
go build -o test-lambda cmd/test/main.go

# Run with defaults (10,000 iterations)
./test-lambda

# Run with custom iterations
./test-lambda 100000

# Run with custom iterations and payload
./test-lambda 50000 "my-custom-payload"
```

### Option 3: Using AWS SAM CLI

If you prefer AWS SAM for local testing:

```bash
# Install AWS SAM CLI (if not installed)
brew install aws-sam-cli

# Create test event
cat > event.json << EOF
{
  "iterations": 10000,
  "payload": "test-payload"
}
EOF

# Create SAM template
cat > template.yaml << EOF
AWSTemplateFormatVersion: '2010-09-09'
Transform: AWS::Serverless-2016-10-31

Resources:
  HashBenchmarkFunction:
    Type: AWS::Serverless::Function
    Properties:
      CodeUri: .
      Handler: bootstrap
      Runtime: provided.al2
      MemorySize: 3538
      Timeout: 90
      Architectures:
        - x86_64
EOF

# Build
GOOS=linux GOARCH=amd64 go build -o bootstrap cmd/lambda/main.go

# Test locally
sam local invoke HashBenchmarkFunction -e event.json
```

### Performance Benchmarks

Run benchmarks to test different workloads:

```bash
# Run multiple iterations
for i in 1000 10000 100000 500000 1000000; do
  echo "Testing $i iterations..."
  go test -run=XXX -bench=. -benchtime=1x ./cmd/lambda/ \
    | grep -E "(Benchmark|ns/op)"
done
```

### Expected Output Example

```json
{
  "service": "go-script",
  "iterations": 10000,
  "payloadBytes": 30,
  "sha256Hex": "a7ffc6f8bf1ed76651c14756a061d662f580ff4de43b49fa82d80a4b80f8434a",
  "durationMs": 1
}
```

## License

MIT
# go-lambda-cpu-benchmark
