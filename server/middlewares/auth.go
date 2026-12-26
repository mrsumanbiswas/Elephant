package middlewares

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/commandlinecoding/elephant/server/models"
	"github.com/commandlinecoding/elephant/server/repository"
	"github.com/commandlinecoding/elephant/server/services"
)

type contextKey string
const UserIDKey contextKey = "userId"

// SessionIDKey holds the signed-in device a request came from. It is empty for
// an access token issued before sessions existed.
const SessionIDKey contextKey = "sessionId"

func AuthGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondUnauthorized(w)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			respondUnauthorized(w)
			return
		}

		uid, sid, err := services.ParseToken(parts[1])
		if err != nil {
			respondUnauthorized(w)
			return
		}

		// A device that was signed out or removed is refused at once, though
		// its access token hasn't run out. (A token from before sessions has
		// no session to check.)
		if sid != "" {
			active, err := repository.NewRefreshTokenRepository().SessionActive(r.Context(), uid, sid)
			if err != nil {
				log.Printf("auth: couldn't check the session: %v", err)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(models.JSONResponse{Success: false, Error: "Couldn't check your sign-in. Try again."})
				return
			}
			if !active {
				respondUnauthorized(w)
				return
			}
		}

		ctx := context.WithValue(r.Context(), UserIDKey, uid)
		ctx = context.WithValue(ctx, SessionIDKey, sid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func respondUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(models.JSONResponse{
		Success: false,
		Error:   "Access token missing, expired or malformed",
	})
}