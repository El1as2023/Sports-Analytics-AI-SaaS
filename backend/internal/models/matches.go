package models

import "time"

type Match struct {
	ID         string    `json:"id" db:"id"`
	APIID      int       `json:"api_id" db:"api_id"`
	LeagueName string    `json:"league_name" db:"league_name"`
	HomeTeam   string    `json:"home_team" db:"home_team"`
	AwayTeam   string    `json:"away_team" db:"away_team"`
	HomeLogo   string    `json:"home_logo" db:"home_logo"`
	AwayLogo   string    `json:"away_logo" db:"away_logo"`
	StartsAt   time.Time `json:"starts_at" db:"starts_at"`
	Status     string    `json:"status" db:"status"`
	HomeScore  int       `json:"home_score" db:"home_score"`
	AwayScore  int       `json:"away_score" db:"away_score"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type APIFootballResponse struct {
	Response []APIMatch `json:"response"`
}

type APIMatch struct {
	Fixture    FixtureInfo `json:"fixture"`
	LeagueInfo LeagueInfo  `json:"league"`
	Teams      TeamsInfo   `json:"teams"`
	Goals      GoalsInfo   `json:"goals"`
}
type FixtureInfo struct {
	ID     int        `json:"id"`
	Date   time.Time  `json:"date"`
	Status StatusInfo `json:"status"`
}

type StatusInfo struct {
	StatusShort string `json:"short"`
}

type LeagueInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type TeamsInfo struct {
	Home TeamDetail `json:"home"`
	Away TeamDetail `json:"away"`
}

type TeamDetail struct {
	Name string `json:"name"`
	Logo string `json:"logo"`
}
type GoalsInfo struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

type MatchDetail struct {
	Match
	RecommendedBet  *string `json:"recommended_bet"`
	ConfidenceScore *int    `json:"confidence_score"`
	ReasoningText   *string `json:"reasoning_text"`
}
