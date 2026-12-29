package http_api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type authUserKey struct {
	// .. just blank ..
}

func (ha *HttpAPI) authenticate(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract the Authorization header.
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			ha.responseUnauthorized(w, "")
			return
		}

		// Expect: Bearer <user-id>
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			ha.responseUnauthorized(w, "")
			return
		}

		// Parse the user ID.
		userID, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || userID <= 0 {
			ha.responseUnauthorized(w, "")
			return
		}

		// Retrieve the user from the database.
		user := &User{}

		err = ha.cfg.DB.Pool.QueryRow(
			r.Context(),
			`
				SELECT id, name
				FROM users
				WHERE id = $1
			`,
			userID,
		).Scan(
			&user.ID,
			&user.Name,
		)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				ha.responseUnauthorized(w, "")
				return
			}

			log.Println("Failed to authenticate user:", err)
			ha.responseInternalServerError(w, "")
			return
		}

		// Attach authenticated user to the request context.
		ctx := context.WithValue(r.Context(), authUserKey{}, user)

		handler(w, r.WithContext(ctx))
	}
}

func (ha *HttpAPI) getAuthenticatedUser(r *http.Request) *User {
	user, _ := r.Context().Value(authUserKey{}).(*User)
	return user
}
