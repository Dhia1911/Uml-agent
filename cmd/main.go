package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"ml-agent/internal/handlers"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ Aucun fichier .env trouvé")
	} else {
		fmt.Println("✅ Variables .env chargées")
	}

	router := gin.Default()

	router.POST("/generate-uml", handlers.GenerateUML)
	router.GET("/health", handlers.HealthCheck)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("🚀 Serveur lancé sur http://localhost:%s\n", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Erreur serveur:", err)
	}
}