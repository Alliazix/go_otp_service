package models

import "time"

// GenerateRequest — что присылает клиент (например, ID заказа или email)
type GenerateRequest struct {
	Payload string `json:"payload"`
}

// TokenResponse — что мы отдаем клиенту
type TokenResponse struct {
	Token     string    `json:"token"`
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expires_at"`
}

// VerifyResponse — результат проверки ссылки
type VerifyResponse struct {
	Valid   bool   `json:"valid"`
	Payload string `json:"payload,omitempty"`
	Message string `json:"message"`
}

// OTPToken — как токен хранится у нас внутри памяти
type OTPToken struct {
	Payload   string
	ExpiresAt time.Time
}
