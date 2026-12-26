package routes

import (
	"net/http"
	"strings"
	"testing"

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
