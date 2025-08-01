package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/go-redis/redis/v8"
)

type SSEService struct {
	RDB *redis.Client
}

func NewSSEService(rdb *redis.Client) *SSEService {
	return &SSEService{RDB: rdb}
}

func (s *SSEService) StreamFlights(searchID string, w io.Writer, ctx context.Context) {
	lastID := "0"
	flusher, ok := w.(http.Flusher)
	timeout := time.After(30 * time.Second) // Timeout 30 detik
	for {
		select {
		case <-ctx.Done():
			log.Println("Stream cancelled due to context cancellation")
			return
		case <-timeout:
			log.Println("Stream timeout, closing connection")
			event := "data: {\"status\": \"timeout\", \"message\": \"No results found within timeout period\"}\n\n"
			w.Write([]byte(event))
			if ok {
				flusher.Flush()
			}
			return
		default:
			streams, err := s.RDB.XRead(ctx, &redis.XReadArgs{
				Streams: []string{"flight.search.results", lastID},
				Block:   0,
				Count:   1,
			}).Result()

			if err != nil {
				if err == context.Canceled {
					log.Println("XRead cancelled:", err)
					return
				}
				log.Println("XRead error:", err)
				time.Sleep(1 * time.Second)
				continue
			}

			for _, stream := range streams {
				for _, msg := range stream.Messages {
					lastID = msg.ID
					dataStr := msg.Values["data"].(string)

					var result map[string]interface{}
					_ = json.Unmarshal([]byte(dataStr), &result)

					if result["search_id"] == searchID {
						event := fmt.Sprintf("data: %s\n\n", dataStr)
						_, err := w.Write([]byte(event))
						if err != nil {
							log.Println("Write error:", err)
							return
						}
						if ok {
							flusher.Flush()
						}
						if result["status"] == "completed" {
							log.Println("Received completed result, closing stream")
							return
						}
					}
				}
			}
		}
	}
}
