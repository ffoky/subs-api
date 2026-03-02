package handler

import "github.com/google/uuid"

type subscriptionResponse struct {
	ID             uuid.UUID `json:"id"`
	ServiceName    string    `json:"service_name"`
	Price          int       `json:"price"`
	UserID         uuid.UUID `json:"user_id"`
	StartDate      string    `json:"start_date"`
	ExpirationDate *string   `json:"expiration_date,omitempty"`
}

type totalCostResponse struct {
	Total int `json:"total"`
}

type errorResponse struct {
	Error string `json:"error"`
}
