package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/mistahuman/gin-mongodb-starter/app/config"
	"github.com/mistahuman/gin-mongodb-starter/app/handlers"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		slog.Error("failed to connect to MongoDB", "error", err)
		panic(err)
	}
	defer client.Disconnect(context.Background())

	if err := client.Ping(ctx, nil); err != nil {
		slog.Error("failed to ping MongoDB", "error", err)
		panic(err)
	}
	slog.Info("connected to MongoDB", "db", cfg.MongoDB)

	db := client.Database(cfg.MongoDB)

	r := gin.Default()
	r.RedirectTrailingSlash = false
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type"},
	}))

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"msg": "Hello " + cfg.AppName + "!"})
	})

	eg := r.Group("/exampleitems")
	{
		eg.GET("/", handlers.ListExampleItems(db))
		eg.POST("/", handlers.CreateExampleItem(db))
		eg.GET("/:id", handlers.GetExampleItem(db))
		eg.PATCH("/:id", handlers.UpdateExampleItem(db))
		eg.DELETE("/:id", handlers.DeleteExampleItem(db))
	}

	slog.Info("server starting", "port", cfg.Port, "app", cfg.AppName, "version", cfg.AppVersion)
	if err := r.Run(":" + cfg.Port); err != nil {
		slog.Error("server error", "error", err)
	}
}
