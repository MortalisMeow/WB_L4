package worker

import (
	"calendar/logger"
	"calendar/models"
	"testing"
	"time"
)

func TestReminder(t *testing.T) {
	log := logger.New(10)
	r := NewReminder(log)

	event := &models.Event{
		ID:        "1",
		Title:     "test event",
		StartTime: time.Now().Add(2 * time.Second),
		RemindAt:  time.Now().Add(100 * time.Millisecond),
	}

	r.Add(event)

	time.Sleep(200 * time.Millisecond)

	r.Stop()
	log.Stop()
}

func TestReminderNoRemindAt(t *testing.T) {
	log := logger.New(10)
	r := NewReminder(log)

	event := &models.Event{
		ID:        "2",
		Title:     "no remind",
		StartTime: time.Now(),
	}

	r.Add(event)

	time.Sleep(100 * time.Millisecond)

	r.Stop()
	log.Stop()
}
