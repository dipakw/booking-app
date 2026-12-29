package ticketing

import (
	"booking-app/core/payment"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

func (t *Ticketing) readBookingRow(row pgx.Row, hasEventDetails bool) (*Booking, error) {
	b := &Booking{
		t: t,
	}

	fields := []any{
		&b.ID,
		&b.UserID,
		&b.EventID,
		&b.TicketTierID,
		&b.Quantity,
		&b.Status,
		&b.TotalAmountCents,
		&b.IdempotencyKey,
		&b.Note,
		&b.ExpiresAt,
		&b.CreatedAt,
		&b.UpdatedAt,
	}

	if hasEventDetails {
		fields = append(fields, &b.EventName, &b.TierName)
	}

	if err := row.Scan(fields...); err != nil {
		return nil, err
	}

	if b.Status == string(BookingStatusPending) && b.ExpiresAt.Before(time.Now()) {
		b.Expired = true
	}

	return b, nil
}

func (t *Ticketing) readBookingRowB(row pgx.Row) (*Booking, error) {
	b := &Booking{
		t: t,
	}

	err := row.Scan(
		&b.ID,
		&b.UserID,
		&b.EventID,
		&b.TicketTierID,
		&b.Quantity,
		&b.Status,
		&b.TotalAmountCents,
		&b.IdempotencyKey,
		&b.Note,
		&b.ExpiresAt,
		&b.CreatedAt,
		&b.UpdatedAt,
		&b.EventName,
		&b.TierName,
	)

	if err != nil {
		return nil, err
	}

	if b.Status == string(BookingStatusPending) && b.ExpiresAt.Before(time.Now()) {
		b.Expired = true
	}

	return b, nil
}

func (t *Ticketing) getBookingById(tx pgx.Tx, id int64) (*Booking, error) {
	row := tx.QueryRow(t.ctx, `
		SELECT
			id,
			user_id,
			event_id,
			ticket_tier_id,
			quantity,
			status,
			total_amount_cents,
			idempotency_key,
			note,
			expires_at,
			created_at,
			updated_at
		FROM bookings
		WHERE id = $1
	`, id)

	booking, err := t.readBookingRow(row, false)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("booking %d not found", id)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve booking: %w", err)
	}

	return booking, nil
}

func (t *Ticketing) getBookingByIdempotencyKey(tx pgx.Tx, userID int64, key string) (*Booking, error) {
	row := tx.QueryRow(t.ctx, `
		SELECT
			id,
			user_id,
			event_id,
			ticket_tier_id,
			quantity,
			status,
			total_amount_cents,
			idempotency_key,
			note,
			expires_at,
			created_at,
			updated_at
		FROM bookings
		WHERE user_id = $1
		  AND idempotency_key = $2
	`, userID, key)

	return t.readBookingRow(row, false)
}

func (t *Ticketing) idempotencyKeyExists(tx pgx.Tx, userID int64, idempotencyKey string) (bool, int64, error) {
	var bookingID int64

	err := tx.QueryRow(t.ctx, `
		SELECT id
		FROM bookings
		WHERE user_id = $1
		  AND idempotency_key = $2
	`, userID, idempotencyKey).Scan(&bookingID)

	if errors.Is(err, pgx.ErrNoRows) {
		return false, 0, nil
	}

	if err != nil {
		return false, 0, fmt.Errorf("failed to check idempotency key: %w", err)
	}

	return true, bookingID, nil
}

func (t *Ticketing) reserveBooking(tx pgx.Tx, b *Booking) (*Booking, error) {
	var price int64

	err := tx.QueryRow(t.ctx, `
        UPDATE ticket_tiers
        SET reserved_quantity = reserved_quantity + $1,
            updated_at = NOW()
        WHERE id = $2
          AND event_id = $3
          AND reserved_quantity + sold_quantity + $1 <= total_quantity
        RETURNING price_usd_cents
    `,
		int32(b.Quantity),
		b.TicketTierID,
		b.EventID,
	).Scan(&price)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInsufficientInventory
	}

	if err != nil {
		return nil, fmt.Errorf("failed to reserve the booking: %w", err)
	}

	b.TotalAmountCents = price * b.Quantity

	return b, nil
}

func (t *Ticketing) recordBooking(tx pgx.Tx, b *Booking) (*Booking, error) {
	row := tx.QueryRow(t.ctx, `
		INSERT INTO bookings (
			user_id,
			event_id,
			ticket_tier_id,
			quantity,
			status,
			total_amount_cents,
			idempotency_key,
			expires_at,
			note
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			NOW() + INTERVAL '1 minute',
			$8
		)
		ON CONFLICT (user_id, idempotency_key)
		DO NOTHING
		RETURNING
			id,
			user_id,
			event_id,
			ticket_tier_id,
			quantity,
			status,
			total_amount_cents,
			idempotency_key,
			note,
			expires_at,
			created_at,
			updated_at
	`,
		b.UserID,
		b.EventID,
		b.TicketTierID,
		int32(b.Quantity),
		BookingStatusPending,
		b.TotalAmountCents,
		b.IdempotencyKey,
		b.Note,
	)

	booking, err := t.readBookingRow(row, false)

	if errors.Is(err, pgx.ErrNoRows) {
		booking, err = t.getBookingByIdempotencyKey(tx, b.UserID, b.IdempotencyKey)

		if err != nil {
			return nil, err
		}

		return booking, ErrDuplicateIdempotency
	}

	if err != nil {
		return nil, fmt.Errorf("failed to record booking: %w", err)
	}

	return booking, nil
}

func (t *Ticketing) watchForPayment(dur time.Duration, bookingID int64) {
	duration := dur + (5 * time.Second)

	time.AfterFunc(duration, func() {
		tx, ctx, err := t.cfg.DB.Tx()
		if err != nil {
			log.Println("Failed to begin a DB transaction:", err.Error())
			return
		}

		defer tx.Rollback(ctx)

		var exists bool

		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM payments
				WHERE booking_id = $1
				AND status = $2
			)
		`, bookingID, payment.StatusCaptured).Scan(&exists)

		if err != nil {
			log.Println("Failed to check booking payment:", err.Error())
			return
		}

		err = t.UnreserveBookingQty(&UnreserveBookingQtyParams{
			ID:   bookingID,
			Note: "Didn't pay on time.",
			Ctx:  ctx,
			Tx:   tx,
		})

		if err != nil {
			log.Println("Failed to unreserve the booking:", bookingID)
			return
		}

		if err := tx.Commit(ctx); err != nil {
			log.Println("Failed to commit transaction:", err.Error())
			return
		}
	})
}
