package analyzer

import (
	"fmt"
	"path/filepath"
	"sync"

	"github.com/WillyGrning/log-analyzer/internal/utils"
	"github.com/WillyGrning/log-analyzer/internal/worker"
)

// FileResult contains analysis results for a single file
type FileResult struct {
	FilePath   string
	MatchCount int
	Error      error
}

// Summary contains overall analysis results
type Summary struct {
	TotalFiles     int
	TotalMatches   int
	TopFile        string
	TopFileMatches int
	FileResults    []FileResult
}

// Analyzer orchestrates the concurrent log analysis
type Analyzer struct {
	keyword    string
	numWorkers int
	scanner    *utils.FileScanner
}

// NewAnalyzer creates a new Analyzer instance
func NewAnalyzer(keyword string, numWorkers int) *Analyzer {
	return &Analyzer{
		keyword:    keyword,
		numWorkers: numWorkers,
		scanner:    utils.NewFileScanner(),
	}
}

// ProcessDirectory processes all log files in a directory concurrently
func (a *Analyzer) ProcessDirectory(dirPath string) (*Summary, error) {
	// Scan for files
	files, err := a.scanner.ScanDirectory(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to scan directory: %w", err)
	}

	// Create worker pool with buffer for results
	pool := worker.NewWorkerPool(a.numWorkers, len(files))
	pool.Start()
	defer pool.Stop()

	// Use WaitGroup to wait for all results
	var wg sync.WaitGroup
	results := make([]FileResult, len(files))

	// Start result collector goroutine
	resultChan := pool.GetResultChan()
	go func() {
		for result := range resultChan {
			results[result.JobID-1] = FileResult{
				FilePath:   result.FilePath,
				MatchCount: result.MatchCount,
				Error:      result.Error,
			}
			wg.Done()
		}
	}()

	// Submit jobs to worker pool
	for i, file := range files {
		job := worker.Job{
			ID:       i + 1, // 1-indexed for readability
			FilePath: file,
			Keyword:  a.keyword,
		}

		wg.Add(1)
		pool.SubmitJob(job)

		// Optional: Log progress
		fmt.Printf("Submitted job %d/%d: %s\n",
			i+1, len(files), filepath.Base(file))
	}

	// Wait for all results to be processed
	wg.Wait()

	// Close result channel after all workers are done
	// Note: In our architecture, the caller should close this
	// but our WorkerPool.Stop() doesn't close it, so we rely on
	// the range loop in the goroutine above to exit when we stop the pool

	// Aggregate results
	summary := a.aggregateResults(results)

	return summary, nil
}

// aggregateResults processes all file results into a summary
func (a *Analyzer) aggregateResults(fileResults []FileResult) *Summary {
	summary := &Summary{
		TotalFiles:     len(fileResults),
		TotalMatches:   0,
		TopFile:        "",
		TopFileMatches: 0,
		FileResults:    fileResults,
	}

	for _, result := range fileResults {
		if result.Error != nil {
			// Skip files with errors but still count them as processed
			continue
		}

		summary.TotalMatches += result.MatchCount

		// Update top file if this one has more matches
		if result.MatchCount > summary.TopFileMatches {
			summary.TopFile = result.FilePath
			summary.TopFileMatches = result.MatchCount
		}
	}

	return summary
}
