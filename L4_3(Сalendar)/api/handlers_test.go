package api

import (
	"bytes"
	"calendar/logger"
	"calendar/models"
	"calendar/worker"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func setup() (*Handler, *models.Store) {
	store := models.NewStore()
	log := logger.New(100)
	reminder := worker.NewReminder(log)
	handler := NewHandler(store, log, reminder)
	return handler, store
}

func TestCreateEvent(t *testing.T) {
	handler, _ := setup()

	event := map[string]interface{}{
		"title":       "test event",
		"description": "test description",
		"start_time":  time.Now().Format(time.RFC3339),
		"end_time":    time.Now().Add(1 * time.Hour).Format(time.RFC3339),
	}

	body, _ := json.Marshal(event)
	req := httptest.NewRequest("POST", "/api/events", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.createEvent(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}

	var created models.Event
	json.Unmarshal(w.Body.Bytes(), &created)

	if created.Title != "test event" {
		t.Errorf("expected 'test event', got '%s'", created.Title)
	}
}

func TestGetEvent(t *testing.T) {
	handler, store := setup()

	event := &models.Event{
		ID:        "123",
		Title:     "get me",
		CreatedAt: time.Now(),
	}
	store.Create(event)

	req := httptest.NewRequest("GET", "/api/events/123", nil)
	w := httptest.NewRecorder()

	handler.getEvent(w, req, "123")

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGetEventNotFound(t *testing.T) {
	handler, _ := setup()

	req := httptest.NewRequest("GET", "/api/events/999", nil)
	w := httptest.NewRecorder()

	handler.getEvent(w, req, "999")

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestDeleteEvent(t *testing.T) {
	handler, store := setup()

	event := &models.Event{
		ID:        "del-me",
		Title:     "delete me",
		CreatedAt: time.Now(),
	}
	store.Create(event)

	req := httptest.NewRequest("DELETE", "/api/events/del-me", nil)
	w := httptest.NewRecorder()

	handler.deleteEvent(w, req, "del-me")

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}

	_, ok := store.Get("del-me")
	if ok {
		t.Error("event should be deleted")
	}
}

func TestListEvents(t *testing.T) {
	handler, store := setup()

	for i := 0; i < 5; i++ {
		store.Create(&models.Event{
			ID:        string(rune('a' + i)),
			Title:     "event",
			CreatedAt: time.Now(),
		})
	}

	req := httptest.NewRequest("GET", "/api/events", nil)
	w := httptest.NewRecorder()

	handler.listEvents(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var events []models.Event
	json.Unmarshal(w.Body.Bytes(), &events)

	if len(events) != 5 {
		t.Errorf("expected 5 events, got %d", len(events))
	}
}

func TestUpdateEvent(t *testing.T) {
	handler, store := setup()

	event := &models.Event{
		ID:        "upd-me",
		Title:     "old title",
		CreatedAt: time.Now(),
	}
	store.Create(event)

	update := map[string]interface{}{
		"title":       "new title",
		"description": "updated",
	}

	body, _ := json.Marshal(update)
	req := httptest.NewRequest("PUT", "/api/events/upd-me", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.updateEvent(w, req, "upd-me")

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	updated, _ := store.Get("upd-me")
	if updated.Title != "new title" {
		t.Errorf("expected 'new title', got '%s'", updated.Title)
	}
}

func TestCreateEventWithReminder(t *testing.T) {
	handler, _ := setup()

	event := map[string]interface{}{
		"title":       "reminder event",
		"description": "should trigger reminder",
		"start_time":  time.Now().Add(1 * time.Minute).Format(time.RFC3339),
		"end_time":    time.Now().Add(2 * time.Hour).Format(time.RFC3339),
		"remind_at":   time.Now().Add(2 * time.Second).Format(time.RFC3339),
	}

	body, _ := json.Marshal(event)
	req := httptest.NewRequest("POST", "/api/events", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.createEvent(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}

	time.Sleep(3 * time.Second)
}
