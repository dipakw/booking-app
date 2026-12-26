package ticketing

import "context"

func New(cfg *Config) (*Ticketing, error) {
	context := context.Background()
	ticketing := &Ticketing{
		ctx: context,
		cfg: cfg,
	}
	return ticketing, nil
}

func (t *Ticketing) Reserve(b *Booking) (*Booking, error) {
	return nil, nil
}

func (b *Booking) Confirm() error {
	return nil
}

func (b *Booking) Fail() error {
	return nil
}

func (t *Ticketing) Bookings(filters *BookingsFilters) (*Bookings, error) {
	return nil, nil
}

func (t *Ticketing) Cleanup() error {
	return nil
}
