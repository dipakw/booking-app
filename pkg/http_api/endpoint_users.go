package http_api

import (
	"log"
	"net/http"
)

func (ha *HttpAPI) endpointListUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := ha.cfg.DB.Pool.Query(
		r.Context(),
		`
			SELECT id, name
			FROM users
			ORDER BY id DESC
		`,
	)
	if err != nil {
		log.Println("Failed to list users:", err)
		ha.responseInternalServerError(w, "Failed to retrieve users")
		return
	}
	defer rows.Close()

	users := make([]User, 0)

	for rows.Next() {
		var user User

		if err := rows.Scan(
			&user.ID,
			&user.Name,
		); err != nil {
			log.Println("Failed to scan user:", err)
			ha.responseInternalServerError(w, "Failed to retrieve users")
			return
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		log.Println("Failed to iterate users:", err)
		ha.responseInternalServerError(w, "Failed to retrieve users")
		return
	}

	ha.responseJson(w, http.StatusOK, users)
}

func (ha *HttpAPI) endpointUserMe(w http.ResponseWriter, r *http.Request) {
	user := ha.getAuthenticatedUser(r)

	if user == nil {
		ha.responseUnauthorized(w, "")
		return
	}

	ha.responseJson(w, http.StatusOK, user)
}
