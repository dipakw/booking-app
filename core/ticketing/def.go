package ticketing

import (
	"booking-app/core/db"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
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
	ErrBookingNotFound       = errors.New("booking not found")
)

type Config struct {
	DB *db.DB
}

type Ticketing struct {
	ctx context.Context
	cfg *Config
}

type Booking struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"user_id"`
	EventID          int64     `json:"event_id"`
	TicketTierID     int64     `json:"ticket_tier_id"`
	Quantity         int64     `json:"quantity"`
	Status           string    `json:"status"`
	TotalAmountCents int64     `json:"total_amount_cents"`
	IdempotencyKey   string    `json:"idempotency_key"`
	Note             string    `json:"note"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	ExpiresAt        time.Time `json:"expires_at"`
	Expired          bool      `json:"expired"`
	EventName        string    `json:"event_name,omitempty"`
	TierName         string    `json:"tier_name,omitempty"`

	// Internal
	t *Ticketing `json:"-"`
}

type BookingsFilters struct {
	BookingID    int64
	EventID      int64
	UserID       int64
	TicketTierID int64
	Status       []string
	PerPage      int64
	Page         int64
}

type Bookings struct {
	Items       []*Booking `json:"items"`
	TotalItems  int64      `json:"total_items"`
	TotalPages  int64      `json:"total_pages"`
	CurrentPage int64      `json:"current_page"`
	PerPage     int64      `json:"per_page"`
}

type BookingConfirmParams struct {
	ID   int64
	Note string
	Tx   pgx.Tx
	Ctx  context.Context
}

type UnreserveBookingQtyParams struct {
	ID   int64
	Note string
	Ctx  context.Context
	Tx   pgx.Tx
}

type FailParams struct {
	Note string
}

type TicketTier struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	PriceUSDCents    int64  `json:"price_usd_cents"`
	TotalQuantity    int64  `json:"total_qty"`
	ReservedQuantity int64  `json:"reserved_qty"`
	SoldQuantity     int64  `json:"sold_qty"`
}

type Event struct {
	ID          int64         `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Tiers       []*TicketTier `json:"tiers"`
}

type EventsFilters struct {
	EventIDs      []int64
	SelectedTiers []int64
}
