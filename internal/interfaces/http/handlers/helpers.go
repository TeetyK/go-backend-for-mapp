package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"
)

func extractBearerToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		return ""
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return ""
	}
	return parts[1]
}

func getUserID(c *gin.Context) string {
	val, exists := c.Get("user_id")
	if !exists {
		return ""
	}
	id, ok := val.(string)
	if !ok {
		return ""
	}
	return id
}

// respondError is a small helper to return JSON errors consistently.
func respondError(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{"error": message})
}
