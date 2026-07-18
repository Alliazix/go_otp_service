package main

import (
	"context"
	"encoding/json"
	"fmt"
	"go_otp_service/internal/config"
	"go_otp_service/internal/models"
	"go_otp_service/internal/storage"
	"net/http"
)

func main() {
	cfg := config.LoadConfig()

	// Контекст для фонового клинера
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store := storage.NewMemoryStorage(ctx)

	// Маршрут 1: Генерация одноразовой ссылки (POST)
	http.HandleFunc("/api/v1/generate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		var req models.GenerateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Payload == "" {
			http.Error(w, "Неверный формат запроса. Укажите 'payload'", http.StatusBadRequest)
			return
		}

		token, expiresAt, err := store.CreateToken(req.Payload, cfg.TokenTTL)
		if err != nil {
			http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
			return
		}

		resp := models.TokenResponse{
			Token:     token,
			Link:      cfg.BaseURL + token,
			ExpiresAt: expiresAt,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// Маршрут 2: Проверка и гашение ссылки (GET)
	http.HandleFunc("/api/v1/verify", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token == "" {
			http.Error(w, "Токен отсутствует", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		payload, err := store.VerifyAndConsume(token)

		if err != nil {
			// Если токен не найден или просрочен
			resp := models.VerifyResponse{Valid: false, Message: err.Error()}
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(resp)
			return
		}

		// Если всё успешно
		resp := models.VerifyResponse{
			Valid:   true,
			Payload: payload,
			Message: "Ссылка успешно валидирована и уничтожена!",
		}
		json.NewEncoder(w).Encode(resp)
	})

	fmt.Printf("[SERVER] OTP Сервис запущен на порту %s\n", cfg.ServerPort)
	if err := http.ListenAndServe(cfg.ServerPort, nil); err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
	}
}
