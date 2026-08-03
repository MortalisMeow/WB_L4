package main

import (
	"calendar/api"
	"calendar/cleaner"
	"calendar/logger"
	"calendar/models"
	"calendar/worker"
	"flag"
	"fmt"
	"net/http"
	"time"
)

func main() {
	port := flag.Int("port", 8080, "server port")
	flag.Parse()

	log := logger.New(1000)
	store := models.NewStore()
	reminder := worker.NewReminder(log)

	clean := cleaner.New(store, log, 10*time.Minute)

	handler := api.NewHandler(store, log, reminder)

	mux := http.NewServeMux()
	handler.Register(mux)

	log.Info("server starting on :%d", *port)

	addr := fmt.Sprintf(":%d", *port)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Error("server failed: %v", err)
	}

	clean.Stop()
	reminder.Stop()
	log.Stop()
}
