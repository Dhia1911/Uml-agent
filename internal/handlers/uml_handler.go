package handlers

import (
	"fmt"
	"net/http"
	"ml-agent/internal/agent"
	"ml-agent/internal/models"

	"github.com/gin-gonic/gin"
)

func GenerateUML(c *gin.Context) {
	fmt.Println("\n📨 Nouvelle requête reçue")

	// Lire le JSON
	var request models.ProjectSpec

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "JSON invalide",
			"details": err.Error(),
		})
		return
	}

	// Valider
	if request.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Le titre est obligatoire",
		})
		return
	}

	if request.Description == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "La description est obligatoire",
		})
		return
	}

	fmt.Printf("📋 Projet reçu : %s\n", request.Title)

	// Lancer l'agent
	myAgent := agent.NewAgent()
	result, err := myAgent.Process(request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Retourner le résultat
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"project": request.Title,
		"files":   result.Files,
		"uml_code": gin.H{
			"class":    result.ClassDiagram,
			"sequence": result.SequenceDiagram,
			"usecase":  result.UseCaseDiagram,
		},
	})
}

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Agent UML opérationnel",
	})
}