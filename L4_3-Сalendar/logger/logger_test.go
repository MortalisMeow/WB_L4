package logger

import (
	"testing"
	"time"
)

func TestLogger(t *testing.T) {
	l := New(10)
	l.Info("test info %d", 42)
	l.Warn("test warn %s", "hello")
	l.Error("test error")

	time.Sleep(50 * time.Millisecond)
	l.Stop()
}

func TestLoggerBuffered(t *testing.T) {
	l := New(100)
	for i := 0; i < 50; i++ {
		l.Info("message %d", i)
	}
	time.Sleep(50 * time.Millisecond)
	l.Stop()
}
