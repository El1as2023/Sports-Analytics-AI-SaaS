package jobs

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
	"github.com/sportaianalytics/backend/internal/ai"
	"github.com/sportaianalytics/backend/internal/clients"
	"github.com/sportaianalytics/backend/internal/repository"
)

func StartMatchFetcher(pool *pgxpool.Pool, client *clients.FootballClient, aiService *ai.AIService) {
	c := cron.New()
	// Оновлення кожного дня о 2 ночі
	_, err := c.AddFunc("0 2 * * *", func() {
		log.Println("[CRON] Починаємо автоматичне оновлення матчів...")
		today := time.Now().Format("2006-01-02")

		matches, err := client.FetchMatches(today)
		if err != nil {
			log.Println("[CRON] Помилка отримання матчів із зовнішнього API: %v\n", err)
			return
		}
		if len(matches) == 0 {
			log.Printf("[CRON] Немає матчів топ-ліг на сьогодні.")
			return
		}
		err = repository.UpsertMatches(pool, matches)
		if err != nil {
			log.Printf("[CRON] Помилка збереження матчів у БД: %v\n", err)
			return
		}
		log.Printf("[CRON] Успішно оновлено/додано матчів: %d, Починається аналітика ШІ.", len(matches))

		savedMatches, _ := repository.GetAllMatches(pool)

		for _, m := range savedMatches {
			log.Printf(" Аналізуємо матч: %s - %s...", m.HomeTeam, m.AwayTeam)

			// Звертаємося до ШІ
			prediction, err := aiService.GeneratePrediction(context.Background(), m)
			if err != nil {
				log.Printf("Помилка ШІ для матчу %d: %v\n", m.ID, err)
				continue
			}

			// Зберігаємо прогноз у БД
			err = repository.SavePrediction(pool, m.ID, prediction.RecommendedBet, prediction.ConfidenceScore, prediction.ReasoningText)
			if err != nil {
				log.Printf("️Помилка збереження прогнозу для матчу %d: %v\n", m.ID, err)
			}

			// АНТИ-БАН: спимо 2 секунди, щоб Groq не заблокував нас за спам запитами
			time.Sleep(5 * time.Second)
		}
		log.Println("[CRON] Усі матчі успішно проаналізовані та збережені!")
	})
	if err != nil {
		log.Fatalf("Помилка ініціалізації Cron: %v", err)
	}
	c.Start()
	log.Println("Планувальник (Cron) успішно запущено!")
}
