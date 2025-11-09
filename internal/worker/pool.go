package worker

import (
	"context"
	"sync"

	"concurrent-scraper/internal/fetcher"
	"concurrent-scraper/internal/model"
)

// StartPool starts N workers that read jobs and write results.
func StartPool(ctx context.Context, workerCount int, jobs <-chan model.Job) <-chan model.Result {
	results := make(chan model.Result)

	var wg sync.WaitGroup
	wg.Add(workerCount)

	for i := 0; i < workerCount; i++ {
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				title, err := fetcher.FetchTitle(ctx, job.URL)
				results <- model.Result{
					URL:   job.URL,
					Title: title,
					Err:   err,
				}
			}
		}(i)
	}

	// close results when all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
