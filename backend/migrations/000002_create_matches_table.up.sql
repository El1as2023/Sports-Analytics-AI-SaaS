CREATE TABLE IF NOT EXISTS matches(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    api_id INT UNIQUE NOT NULL,
    league_name VARCHAR(100) NOT NULL,
    home_team VARCHAR(100) NOT NULL,
    away_team VARCHAR(100) NOT NULL,
    home_logo TEXT,
    away_logo TEXT,
    starts_at TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(50) DEFAULT 'SCHEDULED',
    home_score INT DEFAULT 0,
    away_score INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_matches_starts_at ON matches(starts_at);
