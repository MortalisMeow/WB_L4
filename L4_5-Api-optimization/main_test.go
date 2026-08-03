package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/calculate?numbers=1,2,3,4,5", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp Response
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Sum != 15 {
		t.Errorf("expected sum 15, got %d", resp.Sum)
	}
	if resp.Count != 5 {
		t.Errorf("expected count 5, got %d", resp.Count)
	}
}

func TestHandlerEmpty(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/calculate", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandlerInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/calculate?numbers=abc,def", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCalculate(t *testing.T) {
	numbers := []int{5, 2, 8, 1, 9, 3}
	result := calculate(numbers)

	if result.Sum != 28 {
		t.Errorf("expected sum 28, got %d", result.Sum)
	}
	if result.Max != 9 {
		t.Errorf("expected max 9, got %d", result.Max)
	}
	if result.Min != 1 {
		t.Errorf("expected min 1, got %d", result.Min)
	}
	if result.Avg != 4.666666666666667 {
		t.Errorf("expected avg 4.666..., got %f", result.Avg)
	}
	if len(result.Values) != 6 {
		t.Errorf("expected 6 values, got %d", len(result.Values))
	}
}
