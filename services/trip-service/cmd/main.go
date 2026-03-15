package main

import (
	"log"
	"net/http"
	h "ride-sharing/services/trip-service/internal/infrastructure/http"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
	"ride-sharing/shared/env"
)

var (
	httpAddr = env.GetString("HTTP_ADDR", ":8083")
)

func main() {
	inmemRepo := repository.NewInmemTripRepository()
	svc := service.NewService(inmemRepo)
	mux := http.NewServeMux()
	httpHandler := h.HttpHandler{
		Service: svc,
	}
	mux.HandleFunc("POST /preview", httpHandler.HandleTripPreview)
	server := &http.Server{
		Addr:    httpAddr,
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// trip, err := service.CreateTrip(ctx, fare)
	// if err != nil {
	// 	log.Fatalf("failed to create trip: %v", err)
	// }

	// log.Println(trip)
	// // temp
	// for {
	// 	time.Sleep(1 * time.Second)
	// 	log.Println("waiting for trip to be created...")
	// }

}
