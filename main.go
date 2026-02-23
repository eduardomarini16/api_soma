package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type SomaRequest struct {
	A int `json:"a"`
	B int `json:"b"`
}

type SomaResponse struct {
	Resultado int `json:"resultado"`
}

func soma(a, b int) int {
	return a + b
}

func main() {
	r := gin.Default()
	// rota
	r.POST("/soma", func(c *gin.Context) {

		var req SomaRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"erro": "JSON INVALIDO",
			})
			return
		}

		resultado := soma(req.A, req.B)

		c.JSON(http.StatusOK, SomaResponse{
			Resultado: resultado,
		})
	})
	r.Run(":8080")
}
