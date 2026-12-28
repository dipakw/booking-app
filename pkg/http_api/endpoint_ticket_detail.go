package http_api

import (
	"booking-app/core/ticketing"
	"booking-app/core/utils"
	"net/http"
)

type eventDetail struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type eventTier struct {
	Event *eventDetail          `json:"event"`
	Tier  *ticketing.TicketTier `json:"tier"`
}

func (ha *HttpAPI) endpointTicketDetail(w http.ResponseWriter, r *http.Request) {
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

	events, err := ha.cfg.Ticketing.Events(&ticketing.EventsFilters{
		EventIDs:      []int64{eventID},
		SelectedTiers: []int64{tierID},
	})

	if err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	if len(events) == 0 || len(events[0].Tiers) == 0 {
		ha.responseNotFound(w, "")
		return
	}

	ha.responseJson(w, http.StatusOK, &eventTier{
		Event: &eventDetail{
			ID:          events[0].ID,
			Name:        events[0].Name,
			Description: events[0].Description,
		},
		Tier: events[0].Tiers[0],
	})
}
