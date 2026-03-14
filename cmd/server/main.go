package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"controlid-api/internal/config"
	"controlid-api/internal/db"
	"controlid-api/internal/handler"
	"controlid-api/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"

	_ "controlid-api/docs"
)

// @title ControlID API
// @version 1.0
// @description Emulator API for ControlID access control devices
// @host localhost:8080
// @BasePath /
func main() {
	cfg := config.Parse()

	fmt.Printf("Starting device: %s\n", cfg.DeviceID)

	database, err := db.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := database.Init(); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	router := gin.Default()

	router.Use(middleware.Latency(cfg.Latency))

	handler.New(router, database, cfg.Latency)

	router.GET("/swagger/*any", ginswagger.WrapHandler(swaggerFiles.Handler))

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server exited")
}
