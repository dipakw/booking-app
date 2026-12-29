package ticketing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"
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

	tx, ctx, err := t.cfg.DB.Tx()
	if err != nil {
		return nil, fmt.Errorf("failed to start a db transaction: %w", err)
	}

	defer tx.Rollback(ctx)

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
			return b, nil
		} else {
			return nil, err
		}
	}

	// 5. Commit the changs.
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit booking: %w", err)
	}

	// 6. Watch for the payment, if not paid in one minute, claim the quantity.
	go t.watchForPayment(1*time.Minute, b.ID)

	return b, nil
}

func (t *Ticketing) Bookings(filters *BookingsFilters) (*Bookings, error) {
	if filters == nil {
		filters = &BookingsFilters{}
	}

	result := &Bookings{
		Items: []*Booking{},
	}

	// Hold conditions here.
	condQuery := ""
	conditions := []any{}

	// Apply booking ID.
	if filters.BookingID > 0 {
		conditions = append(conditions, filters.BookingID)
		condQuery += fmt.Sprintf(" AND id = $%d", len(conditions))
	}

	// Apply event ID.
	if filters.EventID > 0 {
		conditions = append(conditions, filters.EventID)
		condQuery += fmt.Sprintf(" AND event_id = $%d", len(conditions))
	}

	// Apply user ID.
	if filters.UserID > 0 {
		conditions = append(conditions, filters.UserID)
		condQuery += fmt.Sprintf(" AND user_id = $%d", len(conditions))
	}

	// Apply ticket tier ID.
	if filters.TicketTierID > 0 {
		conditions = append(conditions, filters.TicketTierID)
		condQuery += fmt.Sprintf(" AND ticket_tier_id = $%d", len(conditions))
	}

	// Apply status.
	statuses := []string{}

	for _, status := range filters.Status {
		if status == string(BookingStatusPending) ||
			status == string(BookingStatusConfirmed) ||
			status == string(BookingStatusFailed) {
			statuses = append(statuses, status)
		}
	}

	if len(statuses) > 0 {
		conditions = append(conditions, statuses)
		condQuery += fmt.Sprintf(" AND status = ANY($%d)", len(conditions))
	}

	// Get the total items.
	err := t.cfg.DB.Pool.QueryRow(
		t.ctx,
		fmt.Sprintf(`SELECT COUNT(*) FROM bookings WHERE 1 = 1 %s`, condQuery),
		conditions...,
	).Scan(&result.TotalItems)

	if err != nil {
		return nil, fmt.Errorf("failed to count records: %w", err)
	}

	// Apply pagination.
	page := filters.Page
	if page <= 0 {
		page = 1
	}

	perPage := filters.PerPage
	if perPage <= 0 {
		perPage = 10
	} else if perPage > 1000 {
		perPage = 1000
	}

	// Prevent integer overflow.
	if page-1 > math.MaxInt64/perPage {
		return nil, errors.New("pagination offset exceeds the supported range")
	}

	offset := (page - 1) * perPage

	queryConditions := append([]any{}, conditions...)

	queryConditions = append(queryConditions, perPage)
	limitPlaceholder := len(queryConditions)

	queryConditions = append(queryConditions, offset)
	offsetPlaceholder := len(queryConditions)

	// Get rows.
	query := fmt.Sprintf(
		`SELECT
			b.*,
			e.name AS event_name,
			tt.name AS tier_name
		FROM bookings b
		LEFT JOIN events e ON e.id = b.event_id
		LEFT JOIN ticket_tiers tt ON tt.id = b.ticket_tier_id
		WHERE 1 = 1 %s
		ORDER BY b.created_at DESC, b.id DESC
		LIMIT $%d OFFSET $%d`,
		condQuery, limitPlaceholder, offsetPlaceholder,
	)

	rows, err := t.cfg.DB.Pool.Query(
		t.ctx,
		query,
		queryConditions...,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to query bookings: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		booking, err := t.readBookingRow(rows, true)
		if err != nil {
			return nil, fmt.Errorf("failed to read booking: %w", err)
		}
		result.Items = append(result.Items, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate bookings: %w", err)
	}

	// Set pagination info.
	result.CurrentPage = page
	result.TotalPages = (result.TotalItems + perPage - 1) / perPage
	result.PerPage = filters.PerPage

	return result, nil
}

func (t *Ticketing) Cleanup() error {
	return nil
}
