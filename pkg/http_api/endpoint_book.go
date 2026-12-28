package http_api

import (
	"booking-app/core/ticketing"
	"booking-app/core/utils"
	"encoding/json"
	"net/http"
)

type bookingPayload struct {
	Qty            int64  `json:"qty"`
	IdempotencyKey string `json:"idempotency_key"`
	Note           string `json:"note"`
}

func (ha *HttpAPI) endpointBookEventTierTicket(w http.ResponseWriter, r *http.Request) {
	// Get the authenticated user.
	user := ha.getAuthenticatedUser(r)

	// Note: max 5000 here for optimzation, example if total number of events can't max out this value,
	// we don't make a db request.
	eventID := utils.ParseInt64(r.PathValue("event_id"), 0, 1, 5000)

	// Note: same as event id, can't max out 10 tiers, no db request.
	// this value could be retrieved from .env to make it configurable.
	tierID := utils.ParseInt64(r.PathValue("tier_id"), 0, 1, 10)

	if eventID == 0 || tierID == 0 {
		ha.responseNotFound(w, "")
		return
	}

	if eventID == 0 || tierID == 0 {
		ha.responseNotFound(w, "")
		return
	}

	var payload bookingPayload

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": "invalid request payload",
		})
		return
	}

	if payload.Qty <= 0 {
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": "quantity must be greater than zero",
		})
		return
	}

	booking, err := ha.cfg.Ticketing.Reserve(&ticketing.Booking{
		UserID:         user.ID,
		EventID:        eventID,
		TicketTierID:   tierID,
		Quantity:       payload.Qty,
		IdempotencyKey: payload.IdempotencyKey,
		Note:           payload.Note,
	})

	if err != nil {
		ha.responseUnprocessableEntity(w, err.Error())
		return
	}

	ha.responseJson(w, http.StatusOK, &KV{
		"id": booking.ID,
	})
}
