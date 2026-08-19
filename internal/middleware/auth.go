package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware kiểm tra tính hợp lệ của JWT
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Lấy token từ header
		token := c.GetHeader("Authorization")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Không có token xác thực"})
			return
		}

		// TODO: Xác thực JWT ở đây

		// Chuyển tiếp request
		c.Next()
	}
}
