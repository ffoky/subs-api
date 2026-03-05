package handler

type createRequest struct {
	ServiceName    string  `json:"service_name"`
	Price          int     `json:"price"`
	UserID         string  `json:"user_id"`
	StartDate      string  `json:"start_date"`
	ExpirationDate *string `json:"expiration_date,omitempty"`
}

type updateRequest struct {
	ServiceName    string  `json:"service_name"`
	Price          int     `json:"price"`
	StartDate      string  `json:"start_date"`
	ExpirationDate *string `json:"expiration_date,omitempty"`
}
