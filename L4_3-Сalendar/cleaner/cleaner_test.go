package cleaner

import (
	"calendar/logger"
	"calendar/models"
	"testing"
	"time"
)

func TestCleaner(t *testing.T) {
	store := models.NewStore()
	log := logger.New(10)

	oldEvent := &models.Event{
		ID:        "old",
		Title:     "old event",
		StartTime: time.Now().Add(-48 * time.Hour),
		EndTime:   time.Now().Add(-47 * time.Hour),
	}
	newEvent := &models.Event{
		ID:        "new",
		Title:     "new event",
		StartTime: time.Now(),
		EndTime:   time.Now().Add(1 * time.Hour),
	}

	store.Create(oldEvent)
	store.Create(newEvent)

	c := New(store, log, 100*time.Millisecond)

	time.Sleep(200 * time.Millisecond)

	events := store.List()
	for _, e := range events {
		if e.ID == "old" && !e.Archived {
			t.Error("old event should be archived")
		}
		if e.ID == "new" && e.Archived {
			t.Error("new event should not be archived")
		}
	}

	c.Stop()
	log.Stop()
}
