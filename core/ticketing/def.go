package ticketing

import (
	"booking-app/core/db"
	"context"
	"errors"
	"time"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusFailed    BookingStatus = "failed"
)

// Errors.

var (
	ErrInsufficientInventory = errors.New("insufficient ticket inventory")
	ErrDuplicateIdempotency  = errors.New("duplicate idempotency")
)

type Config struct {
	DB *db.DB
}

type Ticketing struct {
	ctx context.Context
	cfg *Config
}

type Booking struct {
	ID               int64
	UserID           int64
	EventID          int64
	TicketTierID     int64
	Quantity         int64
	Status           string
	TotalAmountCents int64
	IdempotencyKey   string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ExpiresAt        time.Time
}

type BookingsFilters struct {
	EventID      int64
	UserID       int64
	TicketTierID int64
	Status       []string
	PerPage      int64
	Page         int64
}

type Bookings struct {
	Items       []*Booking
	TotalPages  int64
	CurrentPage int64
}
