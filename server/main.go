package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Yohoia/DiDa-todo/server/database"
	"github.com/Yohoia/DiDa-todo/server/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	check := flag.Bool("check-config", false, "validate configuration without connecting to external services")
	sandbox := flag.Bool("sandbox", false, "require TLS for the hosted test database")
	flag.Parse()
	_ = godotenv.Load()
	cfg, err := loadConfig(*sandbox || os.Getenv("DIDA_SANDBOX") == "1")
	if err != nil {
		log.Fatalf("invalid configuration:\n%v", err)
	}
	if *check {
		log.Println("Configuration valid. No external requests were made.")
		return
	}
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	mail := service.ResendMailer(cfg.resendKey, cfg.resendFrom)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	store, err := database.Open(ctx, cfg.databaseURL)
	cancel()
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	server := http.Server{Addr: ":" + port, Handler: service.Handler(store, cfg.jwtSecret, mail),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 12 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("DiDa API listening on port %s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
