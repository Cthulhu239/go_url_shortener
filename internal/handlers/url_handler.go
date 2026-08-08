package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GenerateURL(c *gin.Context) {
	shortURL := 1
	c.JSON(http.StatusCreated, gin.H{
		"short_url": shortURL,
	})
}
