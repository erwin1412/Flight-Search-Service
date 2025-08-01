package main

import (
	"log"
	"provider-service/repository"
)

func main() {
	log.Println("Provider Service started")

	repository.StartProviderWorker()
}
