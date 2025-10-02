package main

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CalendarHandler gin handler
type CalendarHandler struct {
	Service *CalendarService
}

type createEventRequest struct {
	UserID int64  `json:"user_id" form:"user_id"`
	Date   string `json:"date" form:"date"`
	Event  string `json:"event" form:"event"`
}

type updateEventRequest struct {
	ID     int64  `json:"id" form:"id"`
	UserID int64  `json:"user_id" form:"user_id"`
	Date   string `json:"date" form:"date"`
	Event  string `json:"event" form:"event"`
}

type deleteEventRequest struct {
	ID int64 `json:"id" form:"id"`
}

// NewCalendarHandler creates CalendarHandler
func NewCalendarHandler(service *CalendarService) *CalendarHandler {
	return &CalendarHandler{service}
}

// CreateEvent creates calendar event
func (h *CalendarHandler) CreateEvent(c *gin.Context) {
	var req createEventRequest
	if err := c.ShouldBind(&req); err != nil {
		h.respondError(c, err)
		return
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		h.respondError(c, err)
		return
	}

	id, err := h.Service.CreateEvent(req.UserID, date, req.Event)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": "created with ID " + strconv.FormatInt(id, 10)})
}

// UpdateEvent updates event
func (h *CalendarHandler) UpdateEvent(c *gin.Context) {
	var req updateEventRequest
	if err := c.ShouldBind(&req); err != nil {
		h.respondError(c, err)
		return
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		h.respondError(c, err)
		return
	}

	err = h.Service.UpdateEvent(req.ID, req.UserID, date, req.Event)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			h.respondError(c, err, 503)
		} else {
			h.respondError(c, err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": "updated"})
}

// DeleteEvent deletes event
func (h *CalendarHandler) DeleteEvent(c *gin.Context) {
	var req deleteEventRequest
	if err := c.ShouldBind(&req); err != nil {
		h.respondError(c, err)
		return
	}

	err := h.Service.DeleteEvent(req.ID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			h.respondError(c, err, 503)
		} else {
			h.respondError(c, err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": "deleted"})
}

// EventsForDay returns events per day
func (h *CalendarHandler) EventsForDay(c *gin.Context) {
	h.eventsForTimePeriod(c, h.Service.EventsForDay)
}

// EventsForWeek returns events per week
func (h *CalendarHandler) EventsForWeek(c *gin.Context) {
	h.eventsForTimePeriod(c, h.Service.EventsForWeek)
}

// EventsForMonth returns events per month
func (h *CalendarHandler) EventsForMonth(c *gin.Context) {
	h.eventsForTimePeriod(c, h.Service.EventsForMonth)
}

func (h *CalendarHandler) eventsForTimePeriod(c *gin.Context, fetchFunc func(int64, time.Time) []Event) {
	userID, date, err := parseParams(c)
	if err != nil {
		h.respondError(c, err)
		return
	}
	events := fetchFunc(userID, date)
	c.JSON(http.StatusOK, gin.H{"result": events})
}

func (h *CalendarHandler) respondError(c *gin.Context, err error, code ...int) {
	status := http.StatusBadRequest
	if len(code) > 0 {
		status = code[0]
	}
	c.JSON(status, gin.H{"error": err.Error()})
}

func parseParams(c *gin.Context) (userID int64, date time.Time, err error) {
	userIDStr := c.Query("user_id")
	dateStr := c.Query("date")
	if userIDStr == "" || dateStr == "" {
		err = &httpError{message: "Missing parameters", code: 400}
		return
	}
	userID, err = strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return
	}
	date, err = time.Parse("2006-01-02", dateStr)
	if err != nil {
		return
	}
	return
}

type httpError struct {
	message string
	code    int
}

func (e *httpError) Error() string {
	return e.message
}
