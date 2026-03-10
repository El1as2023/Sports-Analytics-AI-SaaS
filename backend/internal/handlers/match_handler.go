package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sportaianalytics/backend/internal/clients"
	"github.com/sportaianalytics/backend/internal/repository"
)

func SyncMatchesHandler(pool *pgxpool.Pool, footballClient *clients.FootballClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		dateStr := c.Query("date")
		if dateStr == "" {
			dateStr = time.Now().Format("2006-01-02")
		}
		matches, err := footballClient.FetchMatches(dateStr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch matches"})
			return
		}
		err = repository.UpsertMatches(pool, matches)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync matches"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Sync matches successfully",
			"date": dateStr, "count": len(matches)})
	}
}

func GetAllMatchesHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		matches, err := repository.GetAllMatches(pool)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch matches"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"matches": matches})
	}
}

func GetMatchByIdHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		matchID := c.Param("id")
		matchDetail, err := repository.GetMatchById(pool, matchID)
		if err != nil {
			log.Printf("🚨 Помилка БД при пошуку матчу %s: %v\n", matchID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch match, not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"match": matchDetail})
	}
}
