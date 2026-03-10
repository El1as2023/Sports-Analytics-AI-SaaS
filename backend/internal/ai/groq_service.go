package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/sashabaranov/go-openai"
	"github.com/sportaianalytics/backend/internal/models"
)

type AIService struct {
	client *openai.Client
}
type AIResponseFormat struct {
	RecommendedBet  string `json:"recommended_bet"`
	ConfidenceScore int    `json:"confidence_score"`
	ReasoningText   string `json:"reasoning_text"`
}

func NewAiService(apiKey string) *AIService {
	config := openai.DefaultConfig(apiKey)
	config.BaseURL = "https://api.groq.com/openai/v1"

	return &AIService{
		client: openai.NewClientWithConfig(config),
	}
}

func (s *AIService) GeneratePrediction(ctx context.Context, match models.Match) (*AIResponseFormat, error) {
	prompt := fmt.Sprintf(`Ти — професійний спортивний аналітик.
Проаналізуй матч: %s проти %s (Ліга: %s).

ВАЖЛИВО: Видай відповідь СУВОРО у форматі JSON. 
Ключі JSON мають бути ВИКЛЮЧНО англійською мовою, точно як у шаблоні нижче. Не перекладай ключі та не додавай зайвого тексту!

Шаблон:
{
  "recommended_bet": "Твоя коротка ставка (наприклад: П1, П2, Нічия, ТБ 2.5)",
  "confidence_score": 85,
  "reasoning_text": "Коротка аналітика українською мовою (до 7-8 речень). Чому ти обрав цю ставку?"
}`,
		match.HomeTeam, match.AwayTeam, match.LeagueName)

	req := openai.ChatCompletionRequest{
		Model: "llama-3.1-8b-instant",
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: "Ти видаєш відповіді суворо у форматі JSON.",
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: prompt,
			},
		},
		ResponseFormat: &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONObject,
		},
	}
	resp, err := s.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("Помилка запиту до Groq: %v", err)
	}
	var prediction AIResponseFormat
	err = json.Unmarshal([]byte(resp.Choices[0].Message.Content), &prediction)
	if err != nil {
		log.Printf("Отримано від ШІ: %s", resp.Choices[0].Message.Content)
		return nil, fmt.Errorf("помилка парсингу відповіді ШІ: %v", err)
	}

	return &prediction, nil
}
