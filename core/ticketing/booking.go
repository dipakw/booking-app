package ticketing

import "errors"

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

func (b *Booking) Confirm() error {
	return nil
}

func (b *Booking) Fail() error {
	return nil
}
