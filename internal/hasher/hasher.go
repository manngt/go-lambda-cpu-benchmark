package hasher

import (
	"crypto/sha256"
	"encoding/hex"
	"runtime"
	"sync"
)

// Hasher defines the interface for hash computation operations.
// This follows the Interface Segregation Principle (ISP) by defining
// a focused interface for hash computation.
type Hasher interface {
	// ComputeHash performs iterative SHA-256 hashing on the payload
	// and returns the final hash as a hexadecimal string
	ComputeHash(payload string, iterations int) string
}

// ConcurrentSHA256Hasher implements the Hasher interface using
// a concurrent worker pool pattern for CPU-intensive operations.
// This follows the Single Responsibility Principle (SRP) by focusing
// solely on concurrent hash computation.
type ConcurrentSHA256Hasher struct {
	numWorkers int
}

// NewConcurrentSHA256Hasher creates a new instance of ConcurrentSHA256Hasher.
// It uses runtime.NumCPU() to determine optimal worker count.
// This follows the Dependency Inversion Principle (DIP) by returning
// the concrete type that can be used as a Hasher interface.
func NewConcurrentSHA256Hasher() *ConcurrentSHA256Hasher {
	return &ConcurrentSHA256Hasher{
		numWorkers: runtime.NumCPU(),
	}
}

// workerJob represents a chunk of work for a worker goroutine
type workerJob struct {
	workerID   int
	startIter  int
	endIter    int
	payload    []byte
}

// workerResult contains the intermediate hash produced by a worker
type workerResult struct {
	workerID int
	hash     []byte
}

// ComputeHash distributes SHA-256 hashing across multiple goroutines
// to maximize CPU utilization. Each worker processes a chunk of iterations
// independently, then results are combined into a final hash.
func (h *ConcurrentSHA256Hasher) ComputeHash(payload string, iterations int) string {
	payloadBytes := []byte(payload)
	
	// Handle edge case: single iteration or very small workload
	if iterations <= h.numWorkers {
		return h.sequentialHash(payloadBytes, iterations)
	}
	
	// Calculate iterations per worker
	iterationsPerWorker := iterations / h.numWorkers
	remainder := iterations % h.numWorkers
	
	// Create channels for jobs and results
	jobs := make(chan workerJob, h.numWorkers)
	results := make([][]byte, h.numWorkers)
	
	// WaitGroup to synchronize worker completion
	var wg sync.WaitGroup
	
	// Launch worker goroutines
	for i := 0; i < h.numWorkers; i++ {
		wg.Add(1)
		go h.worker(jobs, results, &wg)
	}
	
	// Distribute work to workers
	currentIter := 0
	for i := 0; i < h.numWorkers; i++ {
		startIter := currentIter
		endIter := startIter + iterationsPerWorker
		
		// Distribute remainder iterations to first workers
		if i < remainder {
			endIter++
		}
		
		jobs <- workerJob{
			workerID:  i,
			startIter: startIter,
			endIter:   endIter,
			payload:   payloadBytes,
		}
		
		currentIter = endIter
	}
	
	// Close jobs channel to signal no more work
	close(jobs)
	
	// Wait for all workers to complete
	wg.Wait()
	
	// Combine all intermediate hashes into final result
	return h.combineHashes(results)
}

// worker is a goroutine that processes hash computation jobs
func (h *ConcurrentSHA256Hasher) worker(jobs <-chan workerJob, results [][]byte, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for job := range jobs {
		// Perform SHA-256 hashing for assigned iterations
		hash := job.payload
		for i := job.startIter; i < job.endIter; i++ {
			hasher := sha256.New()
			hasher.Write(hash)
			hash = hasher.Sum(nil)
		}
		
		// Store result at worker's index
		results[job.workerID] = hash
	}
}

// sequentialHash performs SHA-256 hashing sequentially without workers
// Used for small workloads where concurrency overhead exceeds benefit
func (h *ConcurrentSHA256Hasher) sequentialHash(payload []byte, iterations int) string {
	hash := payload
	for i := 0; i < iterations; i++ {
		hasher := sha256.New()
		hasher.Write(hash)
		hash = hasher.Sum(nil)
	}
	return hex.EncodeToString(hash)
}

// combineHashes aggregates all worker results into a single final hash
func (h *ConcurrentSHA256Hasher) combineHashes(intermediateHashes [][]byte) string {
	// Concatenate all intermediate hashes
	var combined []byte
	for _, hash := range intermediateHashes {
		combined = append(combined, hash...)
	}
	
	// Compute final SHA-256 of combined hashes
	finalHasher := sha256.New()
	finalHasher.Write(combined)
	finalHash := finalHasher.Sum(nil)
	
	return hex.EncodeToString(finalHash)
}
