package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"hash-gocode/internal/handler"
	"hash-gocode/internal/hasher"
)

func main() {
	// Create hasher instance - follows Open/Closed Principle (OCP)
	// by allowing different hasher implementations without modifying this code
	sha256Hasher := hasher.NewConcurrentSHA256Hasher()
	
	// Create handler with dependency injection - follows Dependency Inversion Principle (DIP)
	benchmarkHandler := handler.NewBenchmarkHandler(sha256Hasher)
	
	// Register Lambda handler
	lambda.Start(benchmarkHandler.Handle)
}
