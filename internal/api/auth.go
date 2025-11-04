package api

import (
	"gobid/internal/jsonutils"
	"net/http"
)

func (api *Api) AuthModdleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		if !api.Sessions.Exists(r.Context(), "AuthenticateUserId") {
			jsonutils.EncodeJson(w, r, http.StatusUnauthorized, map[string]any{
				"message": "must be logged in",
			})

			return
		}
		next.ServeHTTP(w, r)
	})
}