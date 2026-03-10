CREATE TABLE IF NOT EXISTS ai_predictions(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    recommended_bet VARCHAR(100) NOT NULL,
    confidence_score INT NOT NULL CHECK ( confidence_score >= 0 AND confidence_score <= 100 ),
    reasoning_text TEXT NOT NULL,
    is_premium BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_ai_predictions_match_id ON ai_predictions(match_id);