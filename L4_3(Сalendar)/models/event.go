package models

import (
	"sync"
	"time"
)

type Event struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	RemindAt    time.Time `json:"remind_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	Archived    bool      `json:"archived"`
}

type Store struct {
	mu     sync.RWMutex
	events map[string]*Event
}

func NewStore() *Store {
	return &Store{
		events: make(map[string]*Event),
	}
}

func (s *Store) Create(event *Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[event.ID] = event
}

func (s *Store) Get(id string) (*Event, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	event, ok := s.events[id]
	return event, ok
}

func (s *Store) Update(event *Event) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.events[event.ID]; !ok {
		return false
	}
	s.events[event.ID] = event
	return true
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.events[id]; !ok {
		return false
	}
	delete(s.events, id)
	return true
}

func (s *Store) List() []*Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Event, 0, len(s.events))
	for _, event := range s.events {
		result = append(result, event)
	}
	return result
}

func (s *Store) ListActive() []*Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Event, 0)
	for _, event := range s.events {
		if !event.Archived {
			result = append(result, event)
		}
	}
	return result
}

func (s *Store) ArchiveOld(before time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, event := range s.events {
		if !event.Archived && event.EndTime.Before(before) {
			event.Archived = true
			count++
		}
	}
	return count
}
