package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sportaianalytics/backend/internal/models"
)

// FootballClient відповідає за всі запити до зовнішнього API
type FootballClient struct {
	APIKey     string
	HTTPClient *http.Client
}

// NewFootballClient створює новий екземпляр клієнта
func NewFootballClient(apiKey string) *FootballClient {
	return &FootballClient{
		APIKey: apiKey,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchMatches отримує всі матчі за конкретну дату (формат "YYYY-MM-DD")
func (c *FootballClient) FetchMatches(date string) ([]models.APIMatch, error) {
	url := fmt.Sprintf("https://v3.football.api-sports.io/fixtures?date=%s", date)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("помилка створення запиту: %v", err)
	}

	// Обов'язкові заголовки для API-Football
	req.Header.Add("x-rapidapi-host", "v3.football.api-sports.io")
	req.Header.Add("x-rapidapi-key", c.APIKey)

	// Виконуємо запит
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("помилка виконання HTTP запиту: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API повернуло помилку, статус код: %d", resp.StatusCode)
	}

	// Декодуємо JSON у наші структури
	var apiResponse models.APIFootballResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, fmt.Errorf("помилка розбору JSON: %v", err)
	}

	topLeagues := map[int]bool{
		2:   true, // Champions League
		3:   true, // Europa League
		39:  true, // Premier League (England)
		140: true, // La Liga (Spain)
		135: true, // Serie A (Italy)
		78:  true, // Bundesliga (Germany)
		61:  true, // Ligue 1 (France)
	}

	var filteredMatches []models.APIMatch

	// Перебираємо всі матчі, які прийшли за день
	for _, match := range apiResponse.Response {
		// Якщо ID ліги цього матчу є в нашому map, додаємо його до фінального списку
		if topLeagues[match.LeagueInfo.ID] {
			filteredMatches = append(filteredMatches, match)
		}
	}

	// Повертаємо тільки відфільтровані матчі
	return filteredMatches, nil
}
