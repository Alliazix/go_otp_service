package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"go_otp_service/internal/models"
	"sync"
	"time"
)

type MemoryStorage struct {
	mu     sync.RWMutex
	tokens map[string]models.OTPToken
}

func NewMemoryStorage(ctx context.Context) *MemoryStorage {
	storage := &MemoryStorage{
		tokens: make(map[string]models.OTPToken),
	}
	// Запускаем фоновую очистку памяти по таймеру
	go storage.startTTLCleaner(ctx)
	return storage
}

// CreateToken генерирует уникальный криптографически безопасный токен и сохраняет его
func (s *MemoryStorage) CreateToken(payload string, ttl time.Duration) (string, time.Time, error) {
	// Генерируем 16 случайных байт (Senior-стандарт вместо предсказуемого матраза)
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", time.Time{}, err
	}
	token := hex.EncodeToString(bytes)
	expiresAt := time.Now().Add(ttl)

	s.mu.Lock()
	s.tokens[token] = models.OTPToken{
		Payload:   payload,
		ExpiresAt: expiresAt,
	}
	s.mu.Unlock()

	return token, expiresAt, nil
}

// VerifyAndConsume проверяет токен и СРАЗУ удаляет его (одноразовое использование)
func (s *MemoryStorage) VerifyAndConsume(token string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	otp, exists := s.tokens[token]
	if !exists {
		return "", errors.New("ссылка не существует или уже была использована")
	}

	// Сразу удаляем, чтобы предотвратить повторный переход по ссылке
	delete(s.tokens, token)

	// Проверяем, не истекло ли время жизни
	if time.Now().After(otp.ExpiresAt) {
		return "", errors.New("время действия одноразовой ссылки истекло")
	}

	return otp.Payload, nil
}

// startTTLCleaner раз в секунду удаляет просроченные ссылки из памяти
func (s *MemoryStorage) startTTLCleaner(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.mu.Lock()
			now := time.Now()
			for token, otp := range s.tokens {
				if now.After(otp.ExpiresAt) {
					delete(s.tokens, token)
				}
			}
			s.mu.Unlock()
		}
	}
}
