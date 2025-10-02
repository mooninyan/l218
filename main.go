package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	_, err := strconv.Atoi(port)
	if err != nil {
		log.Fatalf("Invalid port: %v", err)
	}

	service := NewCalendarService()
	handler := NewCalendarHandler(service)

	r := setUpRouter(handler)

	log.Printf("Server listening on port %s", port)
	r.Run(":" + port)
}

func setUpRouter(handler *CalendarHandler) *gin.Engine {
	r := gin.Default()
	r.Use(loggingMiddleware)

	r.POST("/create_event", handler.CreateEvent)
	r.POST("/update_event", handler.UpdateEvent)
	r.POST("/delete_event", handler.DeleteEvent)
	r.GET("/events_for_day", handler.EventsForDay)
	r.GET("/events_for_week", handler.EventsForWeek)
	r.GET("/events_for_month", handler.EventsForMonth)
	return r
}

func loggingMiddleware(c *gin.Context) {
	start := time.Now()
	log.Printf("Started %s %s", c.Request.Method, c.Request.URL.String())
	c.Next()
	duration := time.Since(start)
	log.Printf("Completed %s in %v", c.Request.URL.String(), duration)
}
