package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"dream11-inference/internal/app"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := app.NewServer(app.Config{
		StartedAt: time.Now().UTC(),
	})

	log.Printf("dream11 inference backend listening on :%s", port)
	if err := http.ListenAndServe(":"+port, server.Routes()); err != nil {
		log.Fatal(err)
	}
}
