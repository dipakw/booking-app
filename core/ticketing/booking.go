package ticketing

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (b *Booking) Validate() error {
	if b.UserID <= 0 {
		return errors.New("invalid user ID")
	}

	if b.EventID <= 0 {
		return errors.New("invalid event ID")
	}

	if b.TicketTierID <= 0 {
		return errors.New("invalid ticket tier ID")
	}

	if b.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	if b.IdempotencyKey == "" {
		return errors.New("idempotency key is required")
	}

	if len(b.IdempotencyKey) > 64 {
		return errors.New("idempotency key cannot exceed 64 characters")
	}

	return nil
}

func (b *Booking) Confirm(params *ConfirmParams) error {
	tx, ctx, err := b.t.cfg.DB.Tx()
	if err != nil {
		return fmt.Errorf("failed to start a db transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Retrieve and lock the booking.
	var (
		status       string
		ticketTierID int64
		eventID      int64
		quantity     int32
	)

	err = tx.QueryRow(ctx, `
		SELECT
			status,
			ticket_tier_id,
			event_id,
			quantity
		FROM bookings
		WHERE id = $1
		FOR UPDATE
	`, b.ID).Scan(
		&status,
		&ticketTierID,
		&eventID,
		&quantity,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBookingNotFound
	}

	if err != nil {
		return fmt.Errorf("failed to retrieve booking: %w", err)
	}

	// 2. Check the current booking status.
	if status == string(BookingStatusConfirmed) {
		return nil
	}

	if status != string(BookingStatusPending) {
		return fmt.Errorf("can't confirm booking with status: %s", status)
	}

	// 3. Set status to confirmed.
	var confirmedStatus string

	err = tx.QueryRow(ctx, `
		UPDATE bookings SET
			status = $1,
			note = $2,
			updated_at = NOW()
		WHERE
			id = $3 AND
			status = $4
		RETURNING status
	`,
		BookingStatusConfirmed,
		params.Note,
		b.ID,
		BookingStatusPending,
	).Scan(&confirmedStatus)

	if err != nil {
		return fmt.Errorf("failed to confirm booking: %w", err)
	}

	// 4. Move reserved quantity to sold.
	err = tx.QueryRow(ctx, `
		UPDATE ticket_tiers SET
			sold_quantity = sold_quantity + $1,
			reserved_quantity = reserved_quantity - $1,
			updated_at = NOW()
		WHERE
			id = $2 AND
			event_id = $3 AND
			reserved_quantity >= $1
		RETURNING id
	`,
		quantity,
		ticketTierID,
		eventID,
	).Scan(new(int64))

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInsufficientInventory
	}

	if err != nil {
		return fmt.Errorf("failed to update ticket inventory: %w", err)
	}

	// 5. Commit changes.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit the changes: %w", err)
	}

	return nil
}

func (b *Booking) Fail(params *FailParams) error {
	tx, ctx, err := b.t.cfg.DB.Tx()
	if err != nil {
		return fmt.Errorf("failed to start a db transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Retrieve and lock the booking.
	var (
		status       string
		ticketTierID int64
		eventID      int64
		quantity     int32
	)

	err = tx.QueryRow(ctx, `
		SELECT
			status,
			ticket_tier_id,
			event_id,
			quantity
		FROM bookings
		WHERE id = $1
		FOR UPDATE
	`, b.ID).Scan(
		&status,
		&ticketTierID,
		&eventID,
		&quantity,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBookingNotFound
	}

	if err != nil {
		return fmt.Errorf("failed to retrieve booking: %w", err)
	}

	// 2. Check the current booking status.
	if status == string(BookingStatusFailed) {
		return nil
	}

	if status != string(BookingStatusPending) {
		return fmt.Errorf("can't fail booking with status: %s", status)
	}

	// 3. Release reserved inventory.
	err = tx.QueryRow(ctx, `
		UPDATE ticket_tiers SET
			reserved_quantity = reserved_quantity - $1,
			updated_at = NOW()
		WHERE
			id = $2 AND
			event_id = $3 AND
			reserved_quantity >= $1
		RETURNING id
	`,
		quantity,
		ticketTierID,
		eventID,
	).Scan(new(int64))

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInsufficientInventory
	}

	if err != nil {
		return fmt.Errorf("failed to release ticket inventory: %w", err)
	}

	// 4. Mark the booking as failed.
	err = tx.QueryRow(ctx, `
		UPDATE bookings SET
			status = $1,
			note = $2,
			updated_at = NOW()
		WHERE
			id = $3 AND
			status = $4
		RETURNING status
	`,
		BookingStatusFailed,
		params.Note,
		b.ID,
		BookingStatusPending,
	).Scan(&status)

	if err != nil {
		return fmt.Errorf("failed to update booking status: %w", err)
	}

	// 5. Commit changes.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit the changes: %w", err)
	}

	return nil
}
