package service

import (
	"bank-api/internal/pkg/logger"
	"context"
	"time"
)

// StartScheduler запускает проверку каждые 12 часов
func StartScheduler(ctx context.Context, repo interface{ ApplyPenalties(context.Context) error }) {
	ticker := time.NewTicker(12 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			logger.Log.Info("Запуск шедулера: проверка просроченных платежей...")
			// Вызов метода репозитория, который начислит +10% штрафа неоплаченным
			if err := repo.ApplyPenalties(context.Background()); err != nil {
				logger.Log.Errorf("Ошибка шедулера: %v", err)
			}
		case <-ctx.Done():
			logger.Log.Info("Шедулер остановлен")
			return
		}
	}
}
