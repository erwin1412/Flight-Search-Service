package handler

import (
	"context"
	"encoding/json"
	"log"

	"main-service/service"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

var ctx = context.Background()

type FlightHandler struct {
	rdb           *redis.Client
	sseService    *service.SSEService
	ForceSearchID string // ✅ untuk unit test
}

func NewFlightHandler(rdb *redis.Client) *FlightHandler {
	return &FlightHandler{
		rdb:        rdb,
		sseService: service.NewSSEService(rdb),
	}
}

type SearchRequest struct {
	From       string `json:"from"`
	To         string `json:"to"`
	Date       string `json:"date"`
	Passengers int    `json:"passengers"`
}

type SearchResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func (h *FlightHandler) SearchFlights(c *fiber.Ctx) error {
	var req SearchRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	searchID := h.ForceSearchID
	if searchID == "" {
		searchID = uuid.New().String()
	}

	payload := map[string]interface{}{
		"search_id":  searchID,
		"from":       req.From,
		"to":         req.To,
		"date":       req.Date,
		"passengers": req.Passengers,
	}

	data, _ := json.Marshal(payload)

	_, err := h.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: "flight.search.requested",
		Values: map[string]interface{}{
			"data": string(data),
		},
	}).Result()

	if err != nil {
		log.Println("Failed to publish request:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to submit search request",
		})
	}

	return c.JSON(SearchResponse{
		Success: true,
		Message: "Search request submitted",
		Data: fiber.Map{
			"search_id": searchID,
			"status":    "processing",
		},
	})
}

func (h *FlightHandler) StreamResults(c *fiber.Ctx) error {
	searchID := c.Params("id")

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		<-c.Context().Done()
		cancel()
	}()

	h.sseService.StreamFlights(searchID, c.Response().BodyWriter(), ctx)

	return nil
}
