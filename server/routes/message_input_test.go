package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commandlinecoding/elephant/server/config"
	"github.com/commandlinecoding/elephant/server/services"
)

func TestMessageRoutesRefuseBadInput(t *testing.T) {
	token := tokenFor(t, sessionUser(t))
	other := sessionUser(t)

	cases := []struct {
		name, method, path string
		body               map[string]string
		want               int
	}{
		{"edit a bad ID", "PUT", "/api/messages/nope", map[string]string{"content": "x"}, http.StatusBadRequest},
		{"send to a bad ID", "POST", "/api/messages", map[string]string{"receiver_id": "nope", "content": "x"}, http.StatusBadRequest},
		{"send to nobody", "POST", "/api/messages", map[string]string{"receiver_id": services.NewSessionID(), "content": "x"}, http.StatusNotFound},
		{"send nothing", "POST", "/api/messages", map[string]string{"receiver_id": other, "content": " "}, http.StatusBadRequest},
		{"send too much", "POST", "/api/messages", map[string]string{"receiver_id": other, "content": strings.Repeat("a", 70<<10)}, http.StatusBadRequest},
		{"upload too much", "POST", "/api/e2ee/keys", map[string]string{"identity_key": strings.Repeat("a", 2<<20)}, http.StatusBadRequest},
	}
	for _, c := range cases {
		if code, resp := callJSON(t, c.method, c.path, token, c.body); code != c.want {
			t.Errorf("%s: %d %s, want %d", c.name, code, resp.Error, c.want)
		}
	}
}

// A wrong password from someone signed in must not look like an expired token,
// and can't be tried without end.
func TestKeyResetPasswordAttempts(t *testing.T) {
	uid := sessionUser(t)
	hash, err := services.HashPassword("right password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := config.DB.Exec(context.Background(), "UPDATE users SET password_hash = $2 WHERE id = $1::uuid", uid, hash); err != nil {
		t.Fatal(err)
	}
	token := tokenFor(t, uid)
	router := newTestRouter()
	var codes []int
	for range 11 {
		req := httptest.NewRequest("POST", "/api/e2ee/reset", strings.NewReader(`{"password":"wrong"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		codes = append(codes, w.Code)
	}
	if codes[0] != http.StatusForbidden || codes[10] != http.StatusTooManyRequests {
		t.Errorf("attempts answered %v, want 403 first and 429 last", codes)
	}
}
