package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sportaianalytics/backend/internal/ai"
	"github.com/sportaianalytics/backend/internal/clients"
	"github.com/sportaianalytics/backend/internal/config"
	"github.com/sportaianalytics/backend/internal/database"
	"github.com/sportaianalytics/backend/internal/handlers"
	"github.com/sportaianalytics/backend/internal/jobs"
)

func main() {
	var cfg *config.Config
	var err error
	cfg, err = config.Load()
	if err != nil {
		log.Fatal("Error loading config: ", err)
	}
	var pool *pgxpool.Pool
	pool, err = database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}
	defer pool.Close()

	footballClient := clients.NewFootballClient(cfg.FootballAPIKey)
	aiService := ai.NewAiService(cfg.GroqAPIKey)
	jobs.StartMatchFetcher(pool, footballClient, aiService)

	var router *gin.Engine = gin.Default()

	api := router.Group("/api")
	{
		api.POST("/matches/sync", handlers.SyncMatchesHandler(pool, footballClient))
		api.GET("/matches", handlers.GetAllMatchesHandler(pool))
		api.GET("/matches/:id", handlers.GetMatchByIdHandler(pool))
	}
	router.Run(":" + cfg.Port)
}
