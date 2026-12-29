package http_api

import (
	"encoding/json"
	"log"
	"net/http"
)

type KV map[string]any

func (ha *HttpAPI) responseJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("Failed to send the JSON response:", err.Error())
	}
}

func (ha *HttpAPI) responseInternalServerError(w http.ResponseWriter, err string) {
	if err != "" {
		log.Println("Internal server error:", err)
	}

	ha.responseJson(w, http.StatusInternalServerError, &KV{
		"error": "Internal server error",
	})
}

func (ha *HttpAPI) responseNotFound(w http.ResponseWriter, err string) {
	if err != "" {
		log.Println("Not found:", err)
	}

	ha.responseJson(w, http.StatusNotFound, &KV{
		"error": "Resource not found",
	})
}

func (ha *HttpAPI) responseUnprocessableEntity(w http.ResponseWriter, err string) {
	ha.responseJson(w, http.StatusUnprocessableEntity, &KV{
		"error": err,
	})
}

func (ha *HttpAPI) responseUnauthorized(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Unauthorized"
	}

	ha.responseJson(w, http.StatusUnauthorized, KV{
		"error": message,
	})
}
