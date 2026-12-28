package http_api

import (
	"context"
	"net/http"
)

type authUserKey struct {
	// .. just blank ..
}

func (ha *HttpAPI) authenticate(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Validate token and retrieve user details.
		user := &AuthUser{
			ID: 1,
		}

		ctx := context.WithValue(r.Context(), authUserKey{}, user)

		handler(w, r.WithContext(ctx))
	}
}

func (ha *HttpAPI) getAuthenticatedUser(r *http.Request) *AuthUser {
	user, _ := r.Context().Value(authUserKey{}).(*AuthUser)
	return user
}
