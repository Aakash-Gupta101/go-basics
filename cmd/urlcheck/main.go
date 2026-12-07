package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type result struct {
	url     string
	status  int
	elapsed time.Duration
	err     error
}

func check(ctx context.Context, client *http.Client, url string, timeout time.Duration) result {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return result{url: url, err: err}
	}

	resp, err := client.Do(req)
	if err != nil {
		return result{url: url, elapsed: time.Since(start), err: err}
	}
	resp.Body.Close()

	return result{url: url, status: resp.StatusCode, elapsed: time.Since(start)}
}

func checkSequential(ctx context.Context, client *http.Client, urls []string, timeout time.Duration) []result {
	results := make([]result, 0, len(urls))
	for _, url := range urls {
		results = append(results, check(ctx, client, url, timeout))
	}
	return results
}

func checkWithWorkers(ctx context.Context, client *http.Client, urls []string, workers int, timeout time.Duration) []result {
	results := make([]result, len(urls))
	jobs := make(chan int)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = check(ctx, client, urls[i], timeout)
			}
		}()
	}

	for i := range urls {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	return results
}

func main() {
	workers := flag.Int("workers", 5, "number of concurrent workers")
	timeout := flag.Duration("timeout", 5*time.Second, "timeout for each request")
	sequential := flag.Bool("sequential", false, "check URLs one by one instead of using workers")
	flag.Parse()

	urls := flag.Args()
	if len(urls) == 0 {
		urls = []string{
			"https://go.dev",
			"https://pkg.go.dev",
			"https://github.com",
			"https://www.google.com",
			"https://example.com",
			"https://httpbin.org/status/404",
		}
	}
	if *workers < 1 {
		*workers = 1
	}

	client := &http.Client{}
	ctx := context.Background()
	start := time.Now()

	var results []result
	if *sequential {
		results = checkSequential(ctx, client, urls, *timeout)
	} else {
		results = checkWithWorkers(ctx, client, urls, *workers, *timeout)
	}

	for _, r := range results {
		if r.err != nil {
			fmt.Printf("ERROR %-35s %v\n", r.url, r.err)
			continue
		}
		fmt.Printf("%-5d %-35s %v\n", r.status, r.url, r.elapsed.Round(time.Millisecond))
	}
	fmt.Printf("checked %d URLs in %v\n", len(results), time.Since(start).Round(time.Millisecond))
}
