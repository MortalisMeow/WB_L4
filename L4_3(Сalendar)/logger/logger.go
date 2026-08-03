package logger

import (
	"fmt"
	"os"
	"time"
)

type LogLevel int

const (
	INFO LogLevel = iota
	WARN
	ERROR
)

type LogMessage struct {
	Level   LogLevel
	Message string
	Time    time.Time
}

type Logger struct {
	ch chan LogMessage
}

func New(bufferSize int) *Logger {
	l := &Logger{
		ch: make(chan LogMessage, bufferSize),
	}
	go l.run()
	return l
}

func (l *Logger) run() {
	for msg := range l.ch {
		level := "INFO"
		switch msg.Level {
		case WARN:
			level = "WARN"
		case ERROR:
			level = "ERROR"
		}
		fmt.Fprintf(os.Stdout, "[%s] %s %s\n", msg.Time.Format(time.RFC3339), level, msg.Message)
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.ch <- LogMessage{
		Level:   INFO,
		Message: fmt.Sprintf(format, args...),
		Time:    time.Now(),
	}
}

func (l *Logger) Warn(format string, args ...interface{}) {
	l.ch <- LogMessage{
		Level:   WARN,
		Message: fmt.Sprintf(format, args...),
		Time:    time.Now(),
	}
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.ch <- LogMessage{
		Level:   ERROR,
		Message: fmt.Sprintf(format, args...),
		Time:    time.Now(),
	}
}

func (l *Logger) Stop() {
	close(l.ch)
}
