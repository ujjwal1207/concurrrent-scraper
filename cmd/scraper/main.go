package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"concurrent-scraper/internal/model"
	"concurrent-scraper/internal/worker"
)

func main() {
	// list of URLs to scrape — later this can come from API/DB/file
	urls := []string{
		"https://golang.org",
		"https://go.dev",
		"https://example.com",
		"https://httpbin.org/html",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	jobs := make(chan model.Job)
	const workerCount = 4

	// start worker pool
	results := worker.StartPool(ctx, workerCount, jobs)

	// send jobs
	go func() {
		for _, u := range urls {
			jobs <- model.Job{URL: u}
		}
		close(jobs)
	}()

	// read results
	for res := range results {
		if res.Err != nil {
			log.Printf("❌ %s -> %v\n", res.URL, res.Err)
			continue
		}
		fmt.Printf("✅ %s -> %s\n", res.URL, res.Title)
	}
}
