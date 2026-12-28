package ticketing

import (
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

func (t *Ticketing) Events(filters *EventsFilters) ([]*Event, error) {
	if filters == nil {
		filters = &EventsFilters{
			EventIDs:      []int64{},
			SelectedTiers: []int64{},
		}
	}

	// Hold the filter args.
	args := make([]any, 0)
	frags := make([]string, 0)

	// Apply the selected events.
	if len(filters.EventIDs) > 0 {
		frags = append(frags, fmt.Sprintf("AND e.id = ANY($%d)", len(args)+1))
		args = append(args, filters.EventIDs)
	}

	// Apply the selected tiers filter.
	if len(filters.SelectedTiers) > 0 {
		frags = append(frags, fmt.Sprintf("AND tt.id = ANY($%d)", len(args)+1))
		args = append(args, filters.SelectedTiers)
	}

	query := fmt.Sprintf(`
		SELECT
			e.id,
			e.name,
			e.description,
			tt.id,
			tt.name,
			tt.description,
			tt.price_usd_cents,
			tt.total_quantity,
			tt.reserved_quantity,
			tt.sold_quantity
		FROM events e
		LEFT JOIN ticket_tiers tt ON tt.event_id = e.id
		%s
		ORDER BY e.id ASC, tt.id ASC
	`, strings.Join(frags, " "))

	rows, err := t.cfg.DB.Pool.Query(t.ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	events := make([]*Event, 0)
	eventMap := make(map[int64]*Event)

	for rows.Next() {
		event := &Event{}
		tier := &TicketTier{}

		var (
			tierID          pgtype.Int8
			tierPrice       pgtype.Int4
			tierTotal       pgtype.Int4
			tierReserved    pgtype.Int4
			tierSold        pgtype.Int4
			tierName        pgtype.Text
			tierDescription pgtype.Text
		)

		err := rows.Scan(
			&event.ID,
			&event.Name,
			&event.Description,
			&tierID,
			&tierName,
			&tierDescription,
			&tierPrice,
			&tierTotal,
			&tierReserved,
			&tierSold,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}

		existing, exists := eventMap[event.ID]
		if !exists {
			event.Tiers = make([]*TicketTier, 0)
			eventMap[event.ID] = event
			events = append(events, event)
			existing = event
		}

		if !tierID.Valid {
			continue
		}

		tier.ID = tierID.Int64
		tier.Name = tierName.String
		tier.Description = tierDescription.String
		tier.PriceUSDCents = int64(tierPrice.Int32)
		tier.TotalQuantity = int64(tierTotal.Int32)
		tier.ReservedQuantity = int64(tierReserved.Int32)
		tier.SoldQuantity = int64(tierSold.Int32)

		existing.Tiers = append(existing.Tiers, tier)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate events: %w", err)
	}

	return events, nil
}
