package main

import (
	"log"

	"eplay-reports/env"
	"eplay-reports/handlers"
	"eplay-reports/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
	log.Println("Successfully loaded .env file")

	err = env.Read()
	if err != nil {
		log.Fatalf("Error reading env file: %v", err)
	}

	router := gin.Default()

	// Apply IP whitelist middleware to all routes
	router.Use(middleware.IPWhitelist())

	router.GET("/api", handlers.RootGet)

	log.Printf("Starting server on port %s", env.Env.Port)
	if err := router.Run(":" + env.Env.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// curl -H "Ocp-Apim-Subscription-Key: 26bdeb635aff4a7fa58aeed2c0084642" "https://api-eplay24.azure-api.net/bi/stats_gb/GetBySkin?id_conto_partner=1955034&token=t|_0p1pxrch0t_s3c0&data_inizio=2026-05-26&data_fine=2026-05-28"
