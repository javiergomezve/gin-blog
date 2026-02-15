package main

import (
	"log"
	"net/http"
	"os"

	"blog/cmd/app/routes"
	"blog/internal/sys/app"
	"blog/internal/sys/db"
)

func main() {
	app.Init()

	if err := db.Init(); err != nil {
		log.Fatalf("initializing database: %v", err)
	}
	defer db.Close()

	host := os.Getenv("HOST")
	if host == "" {
		host = ":3000"
	}

	mux := routes.NewMux()

	app.Log.Printf("server listening on %s", host)
	if err := http.ListenAndServe(host, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
