package routes

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/commandlinecoding/elephant/server/env"
	"github.com/commandlinecoding/elephant/server/repository"
	"github.com/commandlinecoding/elephant/server/services"
	"github.com/golang-jwt/jwt/v5"
)

// oldRefreshToken is a refresh token as issued before the "typ" claim.
func oldRefreshToken(t *testing.T, uid, sid string) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": uid, "sid": sid, "jti": services.NewSessionID(),
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
	}).SignedString([]byte(env.JWT_SECRET))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRefreshAndAccessTokensAreNotInterchangeable(t *testing.T) {
	uid := sessionUser(t)
	pair := startSession(t, uid, "Pixel 8")

	old := oldRefreshToken(t, uid, pair.SessionID)
	for name, tok := range map[string]string{"new": pair.RefreshToken, "old": old} {
		if code, _ := callJSON(t, "GET", "/api/users/me", tok, nil); code != http.StatusUnauthorized {
			t.Errorf("the %s refresh token as an access token: %d, want 401", name, code)
		}
	}
	if code, _ := callJSON(t, "POST", "/api/auth/refresh", "", map[string]string{"refresh_token": pair.AccessToken}); code != http.StatusUnauthorized {
		t.Errorf("an access token as a refresh token: %d, want 401", code)
	}

	// A refresh token issued before the claim still refreshes.
	sid := services.NewSessionID()
	old = oldRefreshToken(t, uid, sid)
	if err := repository.NewRefreshTokenRepository().StoreSessionToken(context.Background(), uid, sid, "Old", services.HashToken(old), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if code, _ := callJSON(t, "POST", "/api/auth/refresh", "", map[string]string{"refresh_token": old}); code != http.StatusOK {
		t.Errorf("an old refresh token: %d, want 200", code)
	}
}
