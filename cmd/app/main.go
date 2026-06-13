package main

import (
	"authservice/internal/config"
	"authservice/internal/handler"
	server "authservice/internal/server/http"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatal(err)
	}
	log.Println(".env load succes!")
	cfg := config.Load()

	handler := handler.NewHandler()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)

	defer cancel()

	server := server.NewHttpServer(&cfg, mux)
	server.Run(ctx)
}
