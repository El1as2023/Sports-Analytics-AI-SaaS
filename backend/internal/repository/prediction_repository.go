package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SavePrediction(pool *pgxpool.Pool, matchID string, recommendedBet string, confidence int, reasoning string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	deleteQuery := `
DELETE FROM 
          ai_predictions WHERE match_id = $1
          `
	_, err := pool.Exec(ctx, deleteQuery, matchID)
	if err != nil {
		return err
	}
	insertQuery := `
INSERT INTO ai_predictions (match_id, recommended_bet, confidence_score, reasoning_text)
VALUES ($1, $2, $3, $4)`

	_, err = pool.Exec(ctx, insertQuery, matchID, recommendedBet, confidence, reasoning)
	if err != nil {
		return err
	}
	return nil
}
