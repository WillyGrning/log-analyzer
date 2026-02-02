package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/WillyGrning/log-analyzer/internal/analyzer"
)

// Version information
const (
	Version = "1.0.0"
)

func main() {
	// Parse command line flags
	dir := flag.String("dir", "", "Directory containing log/text files (required)")
	keyword := flag.String("keyword", "", "Keyword to search for (required)")
	workers := flag.Int("workers", 5, "Number of concurrent workers")
	showVersion := flag.Bool("version", false, "Show version information")
	help := flag.Bool("help", false, "Show help message")

	flag.Parse()

	// Show version
	if *showVersion {
		fmt.Printf("Log Analyzer v%s\n", Version)
		return
	}

	// Show help
	if *help {
		flag.Usage()
		return
	}

	// Validate required arguments
	if *dir == "" || *keyword == "" {
		fmt.Println("Error: --dir and --keyword are required")
		flag.Usage()
		os.Exit(1)
	}

	// Validate worker count
	if *workers <= 0 {
		fmt.Println("Error: worker count must be greater than 0")
		flag.Usage()
		os.Exit(1)
	}

	// Validate directory exists
	if _, err := os.Stat(*dir); os.IsNotExist(err) {
		log.Fatalf("Error: directory '%s' does not exist", *dir)
	}

	// Start timing
	startTime := time.Now()

	// Create analyzer instance
	analyzerInstance := analyzer.NewAnalyzer(*keyword, *workers)

	// Process files
	summary, err := analyzerInstance.ProcessDirectory(*dir)
	if err != nil {
		log.Fatalf("Error processing directory: %v", err)
	}

	// Calculate execution time
	executionTime := time.Since(startTime)

	// Display results
	displayResults(summary, executionTime)
}

func displayResults(summary *analyzer.Summary, execTime time.Duration) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("LOG ANALYSIS SUMMARY")
	fmt.Println(strings.Repeat("=", 60))

	fmt.Printf("\n📊 Overall Statistics:\n")
	fmt.Printf("   Total files processed: %d\n", summary.TotalFiles)
	fmt.Printf("   Total keyword matches: %d\n", summary.TotalMatches)
	fmt.Printf("   Execution time: %v\n", execTime.Round(time.Millisecond))

	if summary.TotalFiles > 0 {
		fmt.Printf("\n🏆 Top File:\n")
		fmt.Printf("   File: %s\n", summary.TopFile)
		fmt.Printf("   Matches: %d\n", summary.TopFileMatches)

		if len(summary.FileResults) > 0 {
			fmt.Printf("\n📄 Per-File Results:\n")
			fmt.Println("   " + strings.Repeat("-", 40))
			for _, result := range summary.FileResults {
				fmt.Printf("   📍 %s: %d matches\n",
					filepath.Base(result.FilePath),
					result.MatchCount)
			}
		}
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
}

func init() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nOptions:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s --dir ./logs --keyword ERROR --workers 10\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --dir /var/log --keyword \"warning\"\n", os.Args[0])
	}
}
