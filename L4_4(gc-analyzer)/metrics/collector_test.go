package metrics

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
)

func TestMetricsHandler(t *testing.T) {
	c := NewCollector()

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	c.MetricsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	body := w.Body.String()
	required := []string{
		"go_gc_count",
		"go_memory_alloc_bytes",
		"go_memory_heap_objects",
	}

	for _, metric := range required {
		if !strings.Contains(body, metric) {
			t.Errorf("missing metric: %s", metric)
		}
	}
}

func TestTextHandler(t *testing.T) {
	c := NewCollector()

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	c.TextHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "GC Cycles") {
		t.Error("missing GC Cycles")
	}
}

func TestCollectUpdates(t *testing.T) {
	c := NewCollector()
	c.Collect()

	if c.startTime.IsZero() {
		t.Error("start time not set")
	}
}

func TestSetGCPercent(t *testing.T) {
	c := NewCollector()
	old := runtime.GOMAXPROCS(0)

	req := httptest.NewRequest("POST", "/gc/percent?value=50", nil)
	w := httptest.NewRecorder()

	c.SetGCPercentHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	runtime.GOMAXPROCS(old)
}

func TestRunGCNow(t *testing.T) {
	c := NewCollector()

	req := httptest.NewRequest("POST", "/gc/now", nil)
	w := httptest.NewRecorder()

	c.RunGCNowHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		bytes    uint64
		expected string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KiB"},
		{1048576, "1.0 MiB"},
		{1073741824, "1.0 GiB"},
	}

	for _, tt := range tests {
		result := formatBytes(tt.bytes)
		if result != tt.expected {
			t.Errorf("formatBytes(%d) = %s, want %s", tt.bytes, result, tt.expected)
		}
	}
}
