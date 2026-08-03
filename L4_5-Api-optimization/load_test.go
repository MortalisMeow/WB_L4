package main

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestLoad(t *testing.T) {
	const requests = 1000

	var wg sync.WaitGroup

	for i := 0; i < requests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			req := httptest.NewRequest(http.MethodGet, "/sum?n=100000", nil)
			w := httptest.NewRecorder()

			sumHandler(w, req)

			if w.Code != http.StatusOK {
				t.Fail()
			}
		}()
	}

	wg.Wait()
}
