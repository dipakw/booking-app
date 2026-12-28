package http_api

import "net/http"

func (ha *HttpAPI) endpointListEvents(w http.ResponseWriter, r *http.Request) {
	list, err := ha.cfg.Ticketing.Events(nil)

	if err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	ha.responseJson(w, http.StatusOK, list)
}
