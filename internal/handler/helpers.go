package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"subsAPI/internal/domain/entity"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func toResponse(sub entity.Subscription) subscriptionResponse {
	resp := subscriptionResponse{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID,
		StartDate:   sub.StartDate.Format("01-2006"),
	}
	if sub.ExpirationDate != nil {
		formatted := sub.ExpirationDate.Format("01-2006")
		resp.ExpirationDate = &formatted
	}
	return resp
}

func parseDate(s string) (time.Time, error) {
	return time.Parse("01-2006", s)
}
