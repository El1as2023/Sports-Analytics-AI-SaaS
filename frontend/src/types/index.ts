export interface Match {
    id: string;
    api_id: number;
    league_name: string;
    home_team: string;
    away_team: string;
    home_logo: string;
    away_logo: string;
    starts_at: string;
    status: string;
    home_score: number;
    away_score: number;
    created_at: string;
}

export interface MatchDetail extends Match {
    recommended_bet: string | null;
    confidence_score: number | null;
    reasoning_text: string | null;
}