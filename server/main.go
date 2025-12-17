package main

import (
	"feedoo/config"
	"feedoo/handlers"
	"feedoo/middleware"
	"feedoo/models"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Database
	config.InitDB()

	// Auto Migrate
	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Feed{},
		&models.Subscription{},
		&models.ReadState{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database migration completed successfully")

	// Initialize Router
	r := gin.Default()

	// CORS Middleware (Simplest form for dev)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// Initialize Handlers
	authHandler := handlers.NewAuthHandler()
	feedHandler := handlers.NewFeedHandler()
	markHandler := handlers.NewMarkHandler()

	api := r.Group("/api")
	{
		// 公开接口 - 认证
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// 受保护接口 - 需要登录
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/feeds", feedHandler.GetFeeds)
			protected.POST("/feeds", feedHandler.AddFeed)
			protected.PUT("/feeds/:feed_id", feedHandler.UpdateSubscription)
			protected.DELETE("/feeds/:feed_id", feedHandler.DeleteFeed)
			protected.GET("/categories", feedHandler.GetCategories)

			protected.GET("/proxy/stream", feedHandler.ProxyStream)
			protected.GET("/proxy/readability", feedHandler.ProxyReadability)

			protected.POST("/mark/read", markHandler.MarkRead)
			protected.POST("/mark/all-read", markHandler.MarkAllRead)
		}
	}

	// Start Server
	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
