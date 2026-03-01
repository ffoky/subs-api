package domain

import "errors"

var (
	ErrPriceNotPositive    = errors.New("price must be positive")
	ErrServiceNameRequired = errors.New("service name is required")
	ErrInvalidPeriod       = errors.New("from date must be before to date")
	ErrNotFound            = errors.New("subscription not found")
)
