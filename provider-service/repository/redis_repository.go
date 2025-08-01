package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

type Flight struct {
	ID            string  `json:"id"`
	Airline       string  `json:"airline"`
	FlightNumber  string  `json:"flight_number"`
	From          string  `json:"from"`
	To            string  `json:"to"`
	DepartureTime string  `json:"departure_time"`
	ArrivalTime   string  `json:"arrival_time"`
	Price         float64 `json:"price"`
	Currency      string  `json:"currency"`
	Available     bool    `json:"available"`
}

func StartProviderWorker() {
	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	if redisHost == "" {
		redisHost = "localhost"
	}
	if redisPort == "" {
		redisPort = "6379"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisHost + ":" + redisPort,
	})

	log.Printf("Connecting to Redis at %s:%s\n", redisHost, redisPort)

	group := "provider-group"
	streamRequested := "flight.search.requested"
	streamResults := "flight.search.results"

	if err := rdb.XGroupCreateMkStream(ctx, streamRequested, group, "0").Err(); err != nil {
		if !strings.Contains(err.Error(), "BUSYGROUP") {
			log.Fatal(err)
		}
	}

	jsonFile, err := os.Open("data/sample.json")
	if err != nil {
		log.Fatal(err)
	}
	defer jsonFile.Close()

	byteValue, _ := ioutil.ReadAll(jsonFile)
	var flights []Flight
	_ = json.Unmarshal(byteValue, &flights)

	log.Println("Provider Worker aktif ...")

	for {
		streams, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    group,
			Consumer: "provider-1",
			Streams:  []string{streamRequested, ">"},
			Count:    1,
			Block:    0,
		}).Result()

		if err != nil {
			log.Println("XReadGroup error:", err)
			time.Sleep(1 * time.Second)
			continue
		}

		for _, stream := range streams {
			for _, msg := range stream.Messages {
				dataStr := msg.Values["data"].(string)

				var req map[string]interface{}
				_ = json.Unmarshal([]byte(dataStr), &req)

				from := req["from"].(string)
				to := req["to"].(string)
				date := req["date"].(string)
				searchID := req["search_id"].(string)

				var results []Flight
				for _, f := range flights {
					if f.From == from && f.To == to && strings.HasPrefix(f.DepartureTime, date) {
						results = append(results, f)
					}
				}

				resBody := map[string]interface{}{
					"search_id": searchID,
					"status":    "completed",
					"results":   results,
				}

				resJson, _ := json.Marshal(resBody)

				_, err = rdb.XAdd(ctx, &redis.XAddArgs{
					Stream: streamResults,
					Values: map[string]interface{}{
						"data": string(resJson),
					},
				}).Result()

				if err != nil {
					log.Println("Publish failed:", err)
				}

				_, _ = rdb.XAck(ctx, streamRequested, group, msg.ID).Result()

				fmt.Println("Processed search:", searchID)
				time.Sleep(1 * time.Second)
			}
		}
	}
}
