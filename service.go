package main

import (
	"time"
)

// CalendarService business logic struct for calendar events
type CalendarService struct {
	store *EventsStore
}

// NewCalendarService produces CalendarService
func NewCalendarService() *CalendarService {
	return &CalendarService{
		store: NewEventsStore(),
	}
}

// CreateEvent creates calendar event
func (s *CalendarService) CreateEvent(userID int64, date time.Time, text string) (int64, error) {
	event := Event{
		UserID: userID,
		Date:   date,
		Text:   text,
	}
	id := s.store.AddEvent(event)
	return id, nil
}

// UpdateEvent updates event
func (s *CalendarService) UpdateEvent(id int64, userID int64, date time.Time, text string) error {
	event := Event{
		ID:     id,
		UserID: userID,
		Date:   date,
		Text:   text,
	}
	return s.store.UpdateEvent(event)
}

// DeleteEvent deletes event
func (s *CalendarService) DeleteEvent(id int64) error {
	return s.store.DeleteEvent(id)
}

// EventsForDay lists events for given date
func (s *CalendarService) EventsForDay(userID int64, date time.Time) []Event {
	return s.store.GetEventsByDate(userID, date)
}

// EventsForWeek lists events for week per given date
func (s *CalendarService) EventsForWeek(userID int64, startDate time.Time) []Event {
	start := startDate
	end := start.AddDate(0, 0, 6) // 7 дней
	return s.store.GetEventsForPeriod(userID, start, end)
}

// EventsForMonth lists events for month per given date
func (s *CalendarService) EventsForMonth(userID int64, date time.Time) []Event {
	year, month, _ := date.Date()
	loc := date.Location()

	firstOfMonth := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)
	start := firstOfMonth
	end := lastOfMonth

	return s.store.GetEventsForPeriod(userID, start, end)
}
