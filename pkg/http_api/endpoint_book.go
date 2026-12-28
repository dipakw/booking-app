package http_api

import "net/http"

func (ha *HttpAPI) endpointBook(w http.ResponseWriter, r *http.Request) {
	ha.responseJson(w, http.StatusOK, &KV{
		"message": "book",
	})
}
