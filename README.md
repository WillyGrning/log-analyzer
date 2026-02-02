# Concurrent Log Processing & Analysis CLI Tool

A production-quality Go application that demonstrates advanced concurrency patterns including goroutines, channels, and worker pools to process and analyze log files efficiently.

## Features

- **Concurrent Processing**: Uses worker pool pattern with configurable worker count
- **Keyword Analysis**: Counts occurrences of specific keywords across multiple files
- **Performance Statistics**: Measures execution time and provides detailed summary
- **Error Resilience**: Gracefully handles file errors without crashing
- **Clean Architecture**: Modular design with separation of concerns

## Tech Stack

- **Language**: Go 1.25.5
- **Concurrency**: Goroutines, Channels, Worker Pool Pattern
- **Error Handling**: Comprehensive error checking and reporting
- **Structure**: Modular internal packages with clear responsibilities

## Concurrency Implementation

### Worker Pool Architecture

The application implements a sophisticated worker pool pattern:

1. **Job Distribution**: Files are distributed to workers via buffered channels
2. **Parallel Processing**: Each worker processes files independently
3. **Result Aggregation**: Results are collected safely without race conditions
4. **Graceful Shutdown**: Proper channel closing and cleanup

### Key Components:

- **Worker Pool**: Manages a pool of concurrent workers
- **Job Queue**: Buffered channel for distributing work
- **Result Channel**: Collects processed results from workers
- **Synchronization**: WaitGroup for coordinating completion

## Installation

```bash
# Clone the repository
git clone https://github.com/WillyGrning/log-analyzer.git
cd log-analyzer

# Build the application
go build -o log-analyzer.exe

# Make it executable (Unix-like systems)
chmod +x log-analyzer

# Check available commands
./log-analyzer --help

# Basic usage: analyze logs for a specific keyword
./log-analyzer --dir ./logs --keyword ERROR

# With custom number of workers
./log-analyzer --dir ./logs --keyword "warning" --workers 10