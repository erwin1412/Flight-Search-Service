package main

import (
	"fmt"
	"log"

	"main-service/handler"
	"main-service/repository"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	rdb := repository.NewRedisClient()
	defer rdb.Close()

	flightHandler := handler.NewFlightHandler(rdb)

	app.Post("/api/flights/search", flightHandler.SearchFlights)
	app.Get("/api/flights/search/:id/stream", flightHandler.StreamResults)

	port := 3000
	log.Printf("Main Service running on port %d", port)
	log.Fatal(app.Listen(fmt.Sprintf(":%d", port)))
}
