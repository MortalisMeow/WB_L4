package api

import (
	"calendar/logger"
	"calendar/models"
	"calendar/worker"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Handler struct {
	store    *models.Store
	logger   *logger.Logger
	reminder *worker.Reminder
}

func NewHandler(store *models.Store, log *logger.Logger, reminder *worker.Reminder) *Handler {
	return &Handler{
		store:    store,
		logger:   log,
		reminder: reminder,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/events", h.handleEvents)
	mux.HandleFunc("/api/events/", h.handleEventByID)
}

func (h *Handler) handleEvents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listEvents(w, r)
	case http.MethodPost:
		h.createEvent(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) handleEventByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/events/")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getEvent(w, r, id)
	case http.MethodPut:
		h.updateEvent(w, r, id)
	case http.MethodDelete:
		h.deleteEvent(w, r, id)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	var event models.Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		h.logger.Error("failed to decode event: %v", err)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	event.ID = uuid.New().String()
	event.CreatedAt = time.Now()
	event.Archived = false

	if event.StartTime.IsZero() {
		event.StartTime = time.Now()
	}
	if event.EndTime.IsZero() {
		event.EndTime = event.StartTime.Add(1 * time.Hour)
	}

	h.store.Create(&event)
	h.logger.Info("event created: %s (%s)", event.ID, event.Title)

	if !event.RemindAt.IsZero() && event.RemindAt.After(time.Now()) {
		h.reminder.Add(&event)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(event)
}

func (h *Handler) getEvent(w http.ResponseWriter, r *http.Request, id string) {
	event, ok := h.store.Get(id)
	if !ok {
		http.Error(w, "event not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}

func (h *Handler) updateEvent(w http.ResponseWriter, r *http.Request, id string) {
	var updated models.Event
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		h.logger.Error("failed to decode event: %v", err)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	updated.ID = id
	existing, ok := h.store.Get(id)
	if !ok {
		http.Error(w, "event not found", http.StatusNotFound)
		return
	}

	updated.CreatedAt = existing.CreatedAt
	updated.Archived = existing.Archived

	if h.store.Update(&updated) {
		h.logger.Info("event updated: %s", id)

		if !updated.RemindAt.IsZero() && updated.RemindAt.After(time.Now()) {
			h.reminder.Add(&updated)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)
	}
}

func (h *Handler) deleteEvent(w http.ResponseWriter, r *http.Request, id string) {
	if h.store.Delete(id) {
		h.logger.Info("event deleted: %s", id)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Error(w, "event not found", http.StatusNotFound)
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	events := h.store.ListActive()
	h.logger.Info("listed %d events", len(events))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}
