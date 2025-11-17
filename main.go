package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"mcp-golang-service/handlers"
)

func main() {
	// 设置 Gin 模式
	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(ginMode)
	}

	// 创建 Gin 路由器
	r := gin.Default()

	// 添加 CORS 中间件
	r.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowedOrigins := os.Getenv("CORS_ORIGINS")
		if allowedOrigins == "" {
			allowedOrigins = "*"
		}

		if allowedOrigins == "*" || origin == allowedOrigins {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", allowedOrigins)
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 健康检查端点
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "mcp-golang-service",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// API 版本 1 路由组
	v1 := r.Group("/api/v1")
	{
		// 计算器端点 - POST
		v1.POST("/calculate", handlers.CalculateHandler)

		// 骰子滚动端点 - GET
		v1.GET("/roll", handlers.RollHandler)
	}

	// 简化的端点路径（向后兼容）
	r.POST("/calculate", handlers.CalculateHandler)
	r.GET("/roll", handlers.RollHandler)

	// 创建 HTTP 服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// 启动服务器
	go func() {
		log.Printf("MCP Service starting on port %s", port)
		log.Printf("Health check: http://localhost:%s/health", port)
		log.Printf("Calculator API: http://localhost:%s/api/v1/calculate", port)
		log.Printf("Roll API: http://localhost:%s/api/v1/roll", port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}