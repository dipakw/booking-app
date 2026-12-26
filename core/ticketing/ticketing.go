package ticketing

import (
	"context"
	"errors"
	"fmt"
)

func New(cfg *Config) (*Ticketing, error) {
	context := context.Background()
	ticketing := &Ticketing{
		ctx: context,
		cfg: cfg,
	}
	return ticketing, nil
}

func (t *Ticketing) Reserve(b *Booking) (*Booking, error) {
	// 1. Validate the booking input.
	if b == nil {
		return nil, errors.New("booking cannot be nil")
	}

	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("invalid booking detail: %w", err)
	}

	tx, err := t.cfg.DB.Pool.Begin(t.ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start a db transaction: %w", err)
	}

	defer tx.Rollback(t.ctx)

	// 2. Check if the idempotency key already exists. If yes, we return the booking.
	if exists, bookingId, err := t.idempotencyKeyExists(tx, b.UserID, b.IdempotencyKey); err != nil {
		return nil, err
	} else if exists {
		return t.getBookingById(tx, bookingId)
	}

	// 3. Reserve the quantity.
	b, err = t.reserveBooking(tx, b)
	if err != nil {
		return nil, err
	}

	// 4. Create the actual booking.
	b, err = t.recordBooking(tx, b)
	if err != nil {
		// Terminating the function here rollssback automatically.
		if err == ErrDuplicateIdempotency {
			fmt.Println("the case..")
			return b, nil
		} else {
			return nil, err
		}
	}

	// 5. Commit the changs.
	if err := tx.Commit(t.ctx); err != nil {
		return nil, fmt.Errorf("failed to commit booking: %w", err)
	}

	return b, nil
}

func (t *Ticketing) Bookings(filters *BookingsFilters) (*Bookings, error) {
	return nil, nil
}

func (t *Ticketing) Cleanup() error {
	return nil
}
