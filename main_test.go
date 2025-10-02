package main

import (
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestRouterFullCoverage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := NewCalendarService()
	handler := NewCalendarHandler(service)
	router := setUpRouter(handler)

	t.Run("Create event success", func(t *testing.T) {
		reqBody := createEventRequest{
			UserID: 1,
			Date:   "2023-12-10",
			Event:  "Встреча",
		}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/create_event", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]string
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Contains(t, resp["result"], "created with ID")
	})

	var createdID int64
	t.Run("Create event captures ID", func(t *testing.T) {
		reqBody := createEventRequest{
			UserID: 2,
			Date:   "2023-12-11",
			Event:  "День рождения",
		}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/create_event", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]string
		json.Unmarshal(w.Body.Bytes(), &resp)
		resultStr := resp["result"]
		assert.Contains(t, resultStr, "created with ID")
		idStr := resultStr[len("created with ID "):]
		id, err := strconv.ParseInt(idStr, 10, 64)
		assert.NoError(t, err)
		createdID = id
	})

	t.Run("Update event success", func(t *testing.T) {
		reqBody := updateEventRequest{
			ID:     createdID,
			UserID: 2,
			Date:   "2023-12-12",
			Event:  "Обновленная встреча",
		}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/update_event", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]string
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, "updated", resp["result"])
	})

	t.Run("Delete event success", func(t *testing.T) {
		delReq := deleteEventRequest{
			ID: createdID,
		}
		body, _ := json.Marshal(delReq)
		req, _ := http.NewRequest("POST", "/delete_event", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]string
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.Equal(t, "deleted", resp["result"])

		req, _ = http.NewRequest("GET", "/events_for_day?user_id=2&date=2023-12-12", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var events []interface{}
		json.Unmarshal(w.Body.Bytes(), &events)
		assert.Len(t, events, 0)
	})

	t.Run("Events for day with data", func(t *testing.T) {
		eventDate := "2023-12-15"
		reqBody := createEventRequest{
			UserID: 3,
			Date:   eventDate,
			Event:  "Мероприятие",
		}
		reqBytes, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/create_event", bytes.NewBuffer(reqBytes))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		req, _ = http.NewRequest("GET", "/events_for_day?user_id=3&date="+eventDate, nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var events map[string][]map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &events)
		assert.Len(t, events, 1)
		event := events["result"]
		assert.Equal(t, "Мероприятие", event[0]["event"])
	})

	t.Run("Events for week", func(t *testing.T) {
		dateStr := "2023-12-12"
		req, _ := http.NewRequest("GET", "/events_for_week?user_id=3&date="+dateStr, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var events map[string][]map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &events)
		assert.Len(t, events["result"], 1)
	})

	t.Run("Events for month", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/events_for_month?user_id=3&date=2023-12-01", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var events map[string][]map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &events)
		assert.Len(t, events["result"], 1)
	})

	t.Run("Missing parameters", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/events_for_day", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Invalid date format", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/events_for_day?user_id=1&date=invalid-date", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Update non-existent event", func(t *testing.T) {
		reqBody := updateEventRequest{
			ID:     99999,
			UserID: 1,
			Date:   "2023-12-01",
			Event:  "Нет такого",
		}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/update_event", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	})

	t.Run("Delete non-existent event", func(t *testing.T) {
		reqBody := deleteEventRequest{ID: 99999}
		body, _ := json.Marshal(reqBody)
		req, _ := http.NewRequest("POST", "/delete_event", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	})
}
