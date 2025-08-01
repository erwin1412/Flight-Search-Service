package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/go-redis/redis/v8"
	redismock "github.com/go-redis/redismock/v8"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestSearchFlights_Success(t *testing.T) {
	app := fiber.New()

	db, mock := redismock.NewClientMock()

	handler := NewFlightHandler(db)
	handler.ForceSearchID = "dummy-id" // ✅ inject id biar payload fix

	app.Post("/api/flights/search", handler.SearchFlights)

	reqBody := SearchRequest{
		From:       "CGK",
		To:         "DPS",
		Date:       "2025-08-01",
		Passengers: 2,
	}

	body, _ := json.Marshal(reqBody)

	payload := map[string]interface{}{
		"search_id":  "dummy-id",
		"from":       reqBody.From,
		"to":         reqBody.To,
		"date":       reqBody.Date,
		"passengers": reqBody.Passengers,
	}
	data, _ := json.Marshal(payload)

	mock.ExpectXAdd(&redis.XAddArgs{
		Stream: "flight.search.requested",
		Values: map[string]interface{}{
			"data": string(data),
		},
	}).SetVal("12345-0")

	req := httptest.NewRequest("POST", "/api/flights/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSearchFlights_BadRequest(t *testing.T) {
	app := fiber.New()

	db, _ := redismock.NewClientMock()
	handler := NewFlightHandler(db)
	app.Post("/api/flights/search", handler.SearchFlights)

	body := []byte(`{`) // Invalid JSON

	req := httptest.NewRequest("POST", "/api/flights/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestSearchFlights_FailedPublish(t *testing.T) {
	app := fiber.New()

	db, mock := redismock.NewClientMock()
	handler := NewFlightHandler(db)
	handler.ForceSearchID = "dummy-id"

	app.Post("/api/flights/search", handler.SearchFlights)

	reqBody := SearchRequest{
		From:       "CGK",
		To:         "DPS",
		Date:       "2025-08-01",
		Passengers: 2,
	}

	body, _ := json.Marshal(reqBody)

	payload := map[string]interface{}{
		"search_id":  "dummy-id",
		"from":       reqBody.From,
		"to":         reqBody.To,
		"date":       reqBody.Date,
		"passengers": reqBody.Passengers,
	}
	data, _ := json.Marshal(payload)

	mock.ExpectXAdd(&redis.XAddArgs{
		Stream: "flight.search.requested",
		Values: map[string]interface{}{
			"data": string(data),
		},
	}).SetErr(context.DeadlineExceeded)

	req := httptest.NewRequest("POST", "/api/flights/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
}
