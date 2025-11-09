# Go Concurrent Web Scraper

A high-performance concurrent web scraper built in Go that extracts page titles from multiple URLs simultaneously using worker pools and goroutines.

## Features

- **Concurrent Processing**: Uses worker pools to scrape multiple URLs simultaneously
- **Context-Based Timeouts**: Implements proper cancellation and timeout handling
- **Clean Architecture**: Well-structured code with separation of concerns
- **Error Handling**: Robust error handling for network failures and parsing issues
- **HTML Parsing**: Extracts page titles from HTML documents

## Project Structure

```
go-concurrent-scraper/
├── cmd/
│   └── scraper/
│       └── main.go          # Entry point
├── internal/
│   ├── fetcher/
│   │   └── fetcher.go       # HTTP client and HTML parsing
│   ├── model/
│   │   └── types.go         # Data structures (Job, Result)
│   └── worker/
│       └── pool.go          # Worker pool implementation
├── go.mod                   # Module dependencies
└── README.md               # This file
```

## How It Works

1. **Job Distribution**: URLs are sent as jobs through a channel
2. **Worker Pool**: Multiple goroutines (workers) process jobs concurrently
3. **Title Extraction**: Each worker fetches HTML and extracts the `<title>` tag
4. **Result Collection**: Results are collected and displayed with success/error status

## Installation

1. **Prerequisites**: Go 1.21+ installed on your system

2. **Clone/Navigate** to the project directory:

   ```bash
   cd go-concurrent-scraper
   ```

3. **Install dependencies**:
   ```bash
   go mod tidy
   ```

## Usage

### Basic Usage

Run the scraper with default URLs:

```bash
go run cmd/scraper/main.go
```

### Expected Output

```
✅ https://golang.org -> The Go Programming Language
✅ https://go.dev -> Go.dev
✅ https://example.com -> Example Domain
✅ https://httpbin.org/html -> Herman Melville - Moby-Dick
```

## Configuration

### Modifying URLs

Edit the `urls` slice in `cmd/scraper/main.go`:

```go
urls := []string{
    "https://golang.org",
    "https://go.dev",
    "https://example.com",
    // Add your URLs here
}
```

### Adjusting Worker Count

Change the `workerCount` constant in `main.go`:

```go
const workerCount = 4  // Increase for more concurrency
```

### Timeout Settings

- **Global timeout**: 20 seconds (configurable in `main.go`)
- **HTTP timeout**: 10 seconds per request (configurable in `fetcher.go`)

## Architecture Details

### Worker Pool Pattern

The scraper uses the worker pool pattern for efficient concurrent processing:

- **Jobs Channel**: Distributes work to available workers
- **Results Channel**: Collects processed results
- **WaitGroup**: Ensures all workers complete before closing results channel

### Components

1. **Fetcher (`internal/fetcher/fetcher.go`)**

   - HTTP client with context support
   - HTML parsing using `golang.org/x/net/html`
   - Title extraction logic

2. **Worker Pool (`internal/worker/pool.go`)**

   - Manages multiple goroutines
   - Coordinates job distribution and result collection

3. **Models (`internal/model/types.go`)**
   - `Job`: Represents a URL to scrape
   - `Result`: Contains URL, extracted title, and error status

## Dependencies

- `golang.org/x/net/html`: HTML parsing library
- Standard library packages: `context`, `net/http`, `sync`

## Performance Considerations

- **Concurrent Workers**: Default 4 workers (adjust based on your needs)
- **HTTP Timeouts**: 10-second timeout per request prevents hanging
- **Context Cancellation**: Global timeout ensures the program doesn't run indefinitely
- **Memory Efficient**: Uses channels for streaming results

## Error Handling

The scraper handles various error scenarios:

- Network connectivity issues
- Invalid URLs
- HTML parsing errors
- Timeout situations
- Missing title tags (returns "(no title)")

## Extending the Scraper

### Adding More Data Extraction

Modify `fetcher.go` to extract additional data:

```go
type Result struct {
    URL         string
    Title       string
    Description string  // Add new fields
    Keywords    []string
    Err         error
}
```

### Different Input Sources

Replace the hardcoded URLs with:

- File input: Read URLs from a text file
- API input: Fetch URLs from a REST API
- Database input: Query URLs from a database

### Output Formats

Add different output formats:

- JSON export
- CSV export
- Database storage

## Building for Production

### Build Binary

```bash
go build -o scraper cmd/scraper/main.go
```

### Cross-Platform Build

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o scraper.exe cmd/scraper/main.go

# Linux
GOOS=linux GOARCH=amd64 go build -o scraper cmd/scraper/main.go

# macOS
GOOS=darwin GOARCH=amd64 go build -o scraper cmd/scraper/main.go
```

## Learning Outcomes

This project demonstrates:

- **Concurrency Patterns**: Worker pools, channels, goroutines
- **Context Usage**: Timeouts and cancellation
- **Error Handling**: Graceful handling of network and parsing errors
- **Clean Architecture**: Separation of concerns with internal packages
- **HTTP Clients**: Custom clients with timeouts
- **HTML Parsing**: Extracting data from web pages

## License

This project is for educational purposes.

---

**Happy Scraping! 🕷️**
