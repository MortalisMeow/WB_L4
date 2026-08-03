package metrics

import (
	"fmt"
	"net/http"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

type Collector struct {
	mu           sync.RWMutex
	startTime    time.Time
	lastGC       time.Time
	gcCount      uint32
	totalAlloc   uint64
	totalFree    uint64
	heapAlloc    uint64
	heapObjects  uint64
	gcPauseTotal time.Duration
}

func NewCollector() *Collector {
	return &Collector{
		startTime: time.Now(),
	}
}

func (c *Collector) Collect() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.gcCount = m.NumGC
	c.totalAlloc = m.TotalAlloc
	c.totalFree = m.TotalAlloc - m.HeapAlloc
	c.heapAlloc = m.HeapAlloc
	c.heapObjects = m.HeapObjects
	c.gcPauseTotal = time.Duration(m.PauseTotalNs)

	if m.LastGC > 0 {
		c.lastGC = time.Unix(0, int64(m.LastGC))
	}
}

func (c *Collector) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	c.Collect()

	c.mu.RLock()
	defer c.mu.RUnlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")

	fmt.Fprintf(w, "# HELP go_gc_analyzer_uptime_seconds Time since service start\n")
	fmt.Fprintf(w, "# TYPE go_gc_analyzer_uptime_seconds gauge\n")
	fmt.Fprintf(w, "go_gc_analyzer_uptime_seconds %.2f\n", time.Since(c.startTime).Seconds())

	fmt.Fprintf(w, "# HELP go_gc_count Total number of GC cycles\n")
	fmt.Fprintf(w, "# TYPE go_gc_count counter\n")
	fmt.Fprintf(w, "go_gc_count %d\n", c.gcCount)

	fmt.Fprintf(w, "# HELP go_gc_pause_total_seconds Total GC pause time\n")
	fmt.Fprintf(w, "# TYPE go_gc_pause_total_seconds counter\n")
	fmt.Fprintf(w, "go_gc_pause_total_seconds %.6f\n", c.gcPauseTotal.Seconds())

	if !c.lastGC.IsZero() {
		fmt.Fprintf(w, "# HELP go_gc_last_time_seconds Timestamp of last GC\n")
		fmt.Fprintf(w, "# TYPE go_gc_last_time_seconds gauge\n")
		fmt.Fprintf(w, "go_gc_last_time_seconds %d\n", c.lastGC.Unix())
	}

	fmt.Fprintf(w, "# HELP go_memory_alloc_bytes Allocated memory\n")
	fmt.Fprintf(w, "# TYPE go_memory_alloc_bytes gauge\n")
	fmt.Fprintf(w, "go_memory_alloc_bytes %d\n", c.heapAlloc)

	fmt.Fprintf(w, "# HELP go_memory_total_alloc_bytes Total allocated (cumulative)\n")
	fmt.Fprintf(w, "# TYPE go_memory_total_alloc_bytes counter\n")
	fmt.Fprintf(w, "go_memory_total_alloc_bytes %d\n", c.totalAlloc)

	fmt.Fprintf(w, "# HELP go_memory_total_free_bytes Total freed (cumulative)\n")
	fmt.Fprintf(w, "# TYPE go_memory_total_free_bytes counter\n")
	fmt.Fprintf(w, "go_memory_total_free_bytes %d\n", c.totalFree)

	fmt.Fprintf(w, "# HELP go_memory_heap_objects Number of heap objects\n")
	fmt.Fprintf(w, "# TYPE go_memory_heap_objects gauge\n")
	fmt.Fprintf(w, "go_memory_heap_objects %d\n", c.heapObjects)
}

func (c *Collector) TextHandler(w http.ResponseWriter, r *http.Request) {
	c.Collect()

	c.mu.RLock()
	defer c.mu.RUnlock()

	w.Header().Set("Content-Type", "text/plain")

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Fprintf(w, "Uptime: %v\n", time.Since(c.startTime).Round(time.Second))
	fmt.Fprintf(w, "Current GC percent: %d\n", debug.SetGCPercent(-1))
	fmt.Fprintf(w, "\n")
	fmt.Fprintf(w, "GC Cycles: %d\n", c.gcCount)
	fmt.Fprintf(w, "Last GC: %v\n", c.lastGC.Format(time.RFC3339))
	fmt.Fprintf(w, "Total GC Pause: %v\n", c.gcPauseTotal.Round(time.Microsecond))
	fmt.Fprintf(w, "\n")
	fmt.Fprintf(w, "Heap Alloc: %s\n", formatBytes(c.heapAlloc))
	fmt.Fprintf(w, "Total Alloc: %s\n", formatBytes(c.totalAlloc))
	fmt.Fprintf(w, "Total Freed: %s\n", formatBytes(c.totalFree))
	fmt.Fprintf(w, "Heap Objects: %d\n", c.heapObjects)
	fmt.Fprintf(w, "\n")
	fmt.Fprintf(w, "Alloc: %s\n", formatBytes(m.Alloc))
	fmt.Fprintf(w, "Sys: %s\n", formatBytes(m.Sys))
	fmt.Fprintf(w, "Mallocs: %d\n", m.Mallocs)
	fmt.Fprintf(w, "Frees: %d\n", m.Frees)
	fmt.Fprintf(w, "Next GC: %s\n", formatBytes(m.NextGC))
	fmt.Fprintf(w, "Num Goroutines: %d\n", runtime.NumGoroutine())
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func (c *Collector) SetGCPercentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var percent int
	if _, err := fmt.Sscanf(r.URL.Query().Get("value"), "%d", &percent); err != nil {
		http.Error(w, "invalid value", http.StatusBadRequest)
		return
	}

	old := debug.SetGCPercent(percent)
	fmt.Fprintf(w, "GC percent changed from %d to %d\n", old, percent)
}

func (c *Collector) RunGCNowHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	runtime.GC()
	fmt.Fprintf(w, "GC triggered\n")
}
