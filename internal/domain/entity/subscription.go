package entity

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID             uuid.UUID
	ServiceName    string
	Price          int
	UserID         uuid.UUID
	StartDate      time.Time
	ExpirationDate *time.Time
}
