package repository

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sportaianalytics/backend/internal/models"
)

func UpsertMatches(pool *pgxpool.Pool, apiMatches []models.APIMatch) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
INSERT INTO matches(
                    api_id, league_name, home_team,away_team,
                    home_logo, away_logo, starts_at, status, home_score,away_score
) VALUES (
          $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) ON CONFLICT (api_id) DO UPDATE SET
                                     status = EXCLUDED.status,
                                     home_score = EXCLUDED.home_score,
                                     away_score = EXCLUDED.away_score,
                                     starts_at = EXCLUDED.starts_at;
`
	for _, m := range apiMatches {
		homeScore := 0
		if m.Goals.Home != nil {
			homeScore = *m.Goals.Home
		}
		awayScore := 0
		if m.Goals.Away != nil {
			awayScore = *m.Goals.Away
		}
		_, err := pool.Exec(ctx, query,
			m.Fixture.ID,
			m.LeagueInfo.Name,
			m.Teams.Home.Name,
			m.Teams.Away.Name,
			m.Teams.Home.Logo,
			m.Teams.Away.Logo,
			m.Fixture.Date,
			m.Fixture.Status.StatusShort,
			homeScore,
			awayScore,
		)
		if err != nil {
			log.Printf("❌ Помилка збереження матчу %d: %v\n", m.Fixture.ID, err)
			continue
		}
	}
	return nil
}

func GetAllMatches(pool *pgxpool.Pool) ([]models.Match, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `
SELECT id, api_id, league_name, home_team, away_team,
		       home_logo, away_logo, starts_at, status, home_score, away_score 
		FROM matches
		ORDER BY starts_at ASC
`
	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	apiMatches := []models.Match{}
	for rows.Next() {
		var m models.Match
		err = rows.Scan(
			&m.ID,
			&m.APIID,
			&m.LeagueName,
			&m.HomeTeam,
			&m.AwayTeam,
			&m.HomeLogo,
			&m.AwayLogo,
			&m.StartsAt,
			&m.Status,
			&m.HomeScore,
			&m.AwayScore,
		)
		if err != nil {
			return nil, err
		}
		apiMatches = append(apiMatches, m)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return apiMatches, nil
}

func GetMatchById(pool *pgxpool.Pool, matchId string) (*models.MatchDetail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
SELECT m.id, m.api_id, m.league_name, m.home_team, m.away_team,
m.home_logo, m.away_logo, m.starts_at, m.status, m.home_score, m.away_score,
p.recommended_bet, p.confidence_score, p.reasoning_text
FROM matches m
LEFT JOIN ai_predictions p ON m.id = p.match_id
WHERE m.id = $1
`

	var detail models.MatchDetail
	err := pool.QueryRow(ctx, query, matchId).Scan(
		&detail.ID,
		&detail.APIID,
		&detail.LeagueName,
		&detail.HomeTeam,
		&detail.AwayTeam,
		&detail.HomeLogo,
		&detail.AwayLogo,
		&detail.StartsAt,
		&detail.Status,
		&detail.HomeScore,
		&detail.AwayScore,
		&detail.RecommendedBet,
		&detail.ConfidenceScore,
		&detail.ReasoningText,
	)
	if err != nil {
		return nil, err
	}
	return &detail, nil
}
