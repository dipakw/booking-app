package http_api

import (
	"net/http"
)

func (ha *HttpAPI) endpointTicketDetail(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("event_id")
	tierID := r.PathValue("tier_id")

	ha.responseJson(w, http.StatusOK, &KV{
		"event": eventID,
		"tier":  tierID,
	})
}
