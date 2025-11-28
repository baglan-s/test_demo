package main

import (
	"log"

	"gitlab.com/baglan-s/test-demo/internal/config"
	"gitlab.com/baglan-s/test-demo/internal/server"
)

func main() {
	config, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	api := server.NewApiServer(config)
	api.Run()
}
