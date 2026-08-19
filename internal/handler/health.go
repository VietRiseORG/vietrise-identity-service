package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthCheck kiểm tra trạng thái sức khỏe của dịch vụ
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "identity",
		"version": "2.1.0",
	})
}
