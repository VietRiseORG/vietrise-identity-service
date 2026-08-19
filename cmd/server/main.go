package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/VietRiseORG/vietrise-identity-service/internal/config"
	"github.com/VietRiseORG/vietrise-identity-service/internal/handler"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Khởi tạo logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Tải cấu hình
	cfg := config.LoadConfig()

	// Cấu hình Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Middleware phục hồi lỗi
	r.Use(gin.Recovery())

	// Middleware ghi log
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("Thông tin request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", time.Since(start),
		)
	})

	// Cấu hình CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Routes
	r.GET("/health", handler.HealthCheck)

	// Khởi tạo HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Khởi động server trong goroutine
	go func() {
		slog.Info("Server đang chạy", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Lỗi khởi động server", "lỗi", err)
			os.Exit(1)
		}
	}()

	// Xử lý graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Đang tắt server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Lỗi khi tắt server", "lỗi", err)
	}

	slog.Info("Server đã tắt hoàn toàn")
}
