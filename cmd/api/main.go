package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"notes-auth/internal/app"
	"notes-auth/internal/server"
	"time"
)

func main() {
	fmt.Println("Server is running....")
	ctx := context.Background()
	ap, err := app.GetApp(ctx)
	if err != nil {
		log.Fatalf("Failed to start: %v", err)
		return
	}
	defer func() {
		if errClose := ap.Close(ctx); err != nil {
			log.Fatalf("Something went wrong: %v", errClose)
		}
	}()

	router := server.NewRouter(ap)

	srv := &http.Server{
		Addr:        ":5000",
		Handler:     router,
		ReadTimeout: 10 * time.Second,
	}

	log.Printf("Server running on %s", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		if err == http.ErrServerClosed {
			log.Println("Server closed")
			return
		}

		log.Fatalf("Server error %v", err)
	}
}
