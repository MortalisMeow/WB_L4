package main

import (
	"net/http"
	"sync"
	"testing"
	"time"
)

func BenchmarkServerLoad(b *testing.B) {
	handlerFunc := http.HandlerFunc(handler)

	b.Run("sequential", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			req, _ := http.NewRequest("GET", "/api/calculate?numbers=1,2,3,4,5,6,7,8,9,10", nil)
			rec := &responseRecorder{headers: make(http.Header)}
			handlerFunc.ServeHTTP(rec, req)
		}
	})

	b.Run("parallel", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				req, _ := http.NewRequest("GET", "/api/calculate?numbers=1,2,3,4,5,6,7,8,9,10", nil)
				rec := &responseRecorder{headers: make(http.Header)}
				handlerFunc.ServeHTTP(rec, req)
			}
		})
	})
}

type responseRecorder struct {
	code    int
	body    []byte
	headers http.Header
}

func (r *responseRecorder) Header() http.Header {
	return r.headers
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.body = append(r.body, b...)
	return len(b), nil
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.code = statusCode
}

func TestLoadConcurrent(t *testing.T) {
	concurrency := 50
	requests := 200

	var wg sync.WaitGroup
	results := make(chan int, requests)

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < requests/concurrency; j++ {
				req, _ := http.NewRequest("GET", "/api/calculate?numbers=10,20,30,40,50", nil)
				rec := &responseRecorder{headers: make(http.Header)}
				http.HandlerFunc(handler).ServeHTTP(rec, req)
				results <- rec.code
			}
		}()
	}

	wg.Wait()
	close(results)

	duration := time.Since(start)

	success := 0
	for code := range results {
		if code == 200 {
			success++
		}
	}

	t.Logf("Completed %d requests in %v (%.0f req/s)", success, duration, float64(success)/duration.Seconds())
}
