package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go-backend-for-mapp/internal/infrastructure/jwt"
)

func Auth(jwtSvc *jwt.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "ต้องการ token การเข้าสู่ระบบ"})
			c.Abort()
			return
		}

		claims, err := jwtSvc.Validate(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token ไม่ถูกต้องหรือหมดอายุ"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Next()
	}
}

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
