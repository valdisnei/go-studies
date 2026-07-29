package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

func worker(ctx context.Context, id int, jobs <-chan string, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for url := range jobs {
		select {
		case <-ctx.Done():
			fmt.Println("worker", id, "cancelled:", ctx.Err())
			return
		default:
		}

		start := time.Now()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			results <- Result{URL: url, Err: err}
			continue
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			results <- Result{URL: url, Err: err}
			continue
		}
		resp.Body.Close()
		results <- Result{
			URL:        url,
			StatusCode: resp.StatusCode,
			Duration:   time.Since(start),
		}
	}
}

func main() {
	urls := []string{
		"https://go.dev",
		"https://www.google.com",
		"https://github.com",
		"https://stackoverflow.com",
		"https://news.ycombinator.com",
		"https://www.wikipedia.org",
		"https://httpstat.us/404",
		"https://httpstat.us/500",
		"https://this-domain-does-not-exist-12345.com",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	jobs := make(chan string, len(urls))
	results := make(chan Result)

	const numWorkers = 3
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, &wg)
	}

	//go func() {
	for _, url := range urls {
		jobs <- url
	}
	close(jobs)
	//}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.Err != nil {
			fmt.Printf("ERROR %-45s %v\n", r.URL, r.Err)
			continue
		}
		fmt.Printf("%d   %-45s %v\n", r.StatusCode, r.URL, r.Duration)
	}

	fmt.Println("\nTotal time: ", time.Since(start))

}
