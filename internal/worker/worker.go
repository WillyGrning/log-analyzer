package worker

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
)

// Job represents a file processing job
type Job struct {
	ID       int
	FilePath string
	Keyword  string
}

// Result represents the result of processing a file
type Result struct {
	JobID      int
	FilePath   string
	MatchCount int
	Error      error
}

// Worker represents a concurrent worker
type Worker struct {
	ID         int
	jobChan    <-chan Job
	resultChan chan<- Result
	stopChan   chan struct{}
	processed  int32 // atomic counter
}

// NewWorker creates a new worker
func NewWorker(id int, jobChan <-chan Job, resultChan chan<- Result) *Worker {
	return &Worker{
		ID:         id,
		jobChan:    jobChan,
		resultChan: resultChan,
		stopChan:   make(chan struct{}),
	}
}

// Start begins processing jobs
func (w *Worker) Start() {
	go func() {
		for {
			select {
			case job, ok := <-w.jobChan:
				if !ok {
					// Channel closed, worker should stop
					return
				}

				// Process the job
				result := w.processJob(job)
				w.resultChan <- result

				// Increment processed count
				atomic.AddInt32(&w.processed, 1)

			case <-w.stopChan:
				// Received stop signal
				return
			}
		}
	}()
}

// Stop signals the worker to stop
func (w *Worker) Stop() {
	close(w.stopChan)
}

// GetProcessedCount returns number of jobs processed by this worker
func (w *Worker) GetProcessedCount() int {
	return int(atomic.LoadInt32(&w.processed))
}

// processJob counts keyword occurrences in a file
func (w *Worker) processJob(job Job) Result {
	file, err := os.Open(job.FilePath)
	if err != nil {
		return Result{
			JobID:      job.ID,
			FilePath:   job.FilePath,
			MatchCount: 0,
			Error:      fmt.Errorf("failed to open file: %w", err),
		}
	}
	defer file.Close()

	// Count keyword occurrences
	scanner := bufio.NewScanner(file)
	matchCount := 0
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		// Count occurrences in this line (case-sensitive for now)
		// Could be extended for case-insensitive search
		count := strings.Count(line, job.Keyword)
		matchCount += count

		// Optional: Log when we find matches (for debugging)
		// if count > 0 {
		//     log.Printf("Worker %d: Found %d matches in %s (line %d)",
		//         w.ID, count, job.FilePath, lineNumber)
		// }
	}

	if err := scanner.Err(); err != nil {
		return Result{
			JobID:      job.ID,
			FilePath:   job.FilePath,
			MatchCount: matchCount,
			Error:      fmt.Errorf("error reading file: %w", err),
		}
	}

	return Result{
		JobID:      job.ID,
		FilePath:   job.FilePath,
		MatchCount: matchCount,
		Error:      nil,
	}
}

// WorkerPool manages multiple workers
type WorkerPool struct {
	workers    []*Worker
	jobChan    chan Job
	resultChan chan Result
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(numWorkers int, resultBufferSize int) *WorkerPool {
	jobChan := make(chan Job, numWorkers*2)
	resultChan := make(chan Result, resultBufferSize)

	workers := make([]*Worker, numWorkers)
	for i := 0; i < numWorkers; i++ {
		workers[i] = NewWorker(i+1, jobChan, resultChan)
	}

	return &WorkerPool{
		workers:    workers,
		jobChan:    jobChan,
		resultChan: resultChan,
	}
}

// Start starts all workers in the pool
func (wp *WorkerPool) Start() {
	for _, worker := range wp.workers {
		worker.Start()
	}
}

// Stop stops all workers in the pool
func (wp *WorkerPool) Stop() {
	// Close job channel to signal workers to stop
	close(wp.jobChan)

	// Wait for results channel to be drained by caller
}

// SubmitJob submits a job to the worker pool
func (wp *WorkerPool) SubmitJob(job Job) {
	wp.jobChan <- job
}

// GetResultChan returns the result channel
func (wp *WorkerPool) GetResultChan() <-chan Result {
	return wp.resultChan
}
