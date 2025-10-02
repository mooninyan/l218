package main

import (
	"sync"
	"time"
)

// Event model for calendar event
type Event struct {
	ID     int64     `json:"id"`
	UserID int64     `json:"user_id"`
	Date   time.Time `json:"date"`
	Text   string    `json:"event"`
}

// EventsStore stores Event
type EventsStore struct {
	mu     sync.RWMutex
	events map[int64]Event
	IntIdentity
}

// IntIdentity id's factory
type IntIdentity interface {
	newIdentity() int64
}

// IntIdentityImpl implements IntIdentity
type IntIdentityImpl struct {
	mu     sync.Mutex
	nextID int64
}

func (ii *IntIdentityImpl) newIdentity() int64 {
	ii.mu.Lock()
	defer ii.mu.Unlock()
	ii.nextID++
	return ii.nextID
}

// NewEventsStore creates EventsStore
func NewEventsStore() *EventsStore {
	return &EventsStore{
		events:      make(map[int64]Event),
		IntIdentity: &IntIdentityImpl{},
	}
}

// AddEvent creates calendar event
func (s *EventsStore) AddEvent(e Event) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.newIdentity()
	s.events[id] = e
	return id
}

// UpdateEvent updates calendar event
func (s *EventsStore) UpdateEvent(e Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.events[e.ID]; !ok {
		return ErrNotFound
	}

	s.events[e.ID] = e
	return nil
}

// DeleteEvent deletes calendar event
func (s *EventsStore) DeleteEvent(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.events[id]; !ok {
		return ErrNotFound
	}

	delete(s.events, id)
	return nil
}

// GetEventsByDate lists events by given date
func (s *EventsStore) GetEventsByDate(userID int64, date time.Time) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []Event
	for _, e := range s.events {
		if e.UserID == userID && sameDay(e.Date, date) {
			result = append(result, e)
		}
	}
	return result
}

// GetEventsForPeriod lists events by period
func (s *EventsStore) GetEventsForPeriod(userID int64, start, end time.Time) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []Event
	for _, e := range s.events {
		if e.UserID == userID && !e.Date.Before(start) && !e.Date.After(end) {
			result = append(result, e)
		}
	}
	return result
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
