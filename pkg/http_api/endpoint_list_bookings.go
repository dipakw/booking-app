package http_api

import (
	"booking-app/core/ticketing"
	"net/http"
)

func (ha *HttpAPI) endpointListBookings(w http.ResponseWriter, r *http.Request) {
	user := ha.getAuthenticatedUser(r)

	bookings, err := ha.cfg.Ticketing.Bookings(&ticketing.BookingsFilters{
		UserID:  user.ID,
		PerPage: 100, // TODO: Make this dynamic.
		Page:    1,   // TODO: Make this dynamic.
	})

	if err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	ha.responseJson(w, http.StatusOK, bookings)
}
