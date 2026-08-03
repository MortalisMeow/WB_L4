package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkSumHandler(b *testing.B) {
	req := httptest.NewRequest(http.MethodGet, "/sum?n=100000", nil)

	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		sumHandler(w, req)
	}
}
