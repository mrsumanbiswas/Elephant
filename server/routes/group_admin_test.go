package routes

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/commandlinecoding/elephant/server/repository"
)

func TestAGroupKeepsAnAdmin(t *testing.T) {
	for _, how := range []string{"leave", "delete account"} {
		t.Run(how, func(t *testing.T) {
			ctx := context.Background()
			g, admin, member, _ := aGroup(t)

			method, path := "POST", "/api/groups/"+g.ID+"/leave"
			if how == "delete account" {
				method, path = "DELETE", "/api/users/me"
			}
			if code, _ := callJSON(t, method, path, admin, nil); code != http.StatusOK {
				t.Fatalf("%s: %d", how, code)
			}
			if code, _ := callJSON(t, "PATCH", "/api/groups/"+g.ID, member, map[string]string{"name": "Still run"}); code != http.StatusOK {
				t.Errorf("the remaining member is not an admin: %d", code)
			}
			members, err := repository.NewGroupRepository().GetGroupMembers(ctx, g.ID)
			if err != nil || len(members) != 1 {
				t.Errorf("members: %v %v", members, err)
			}
		})
	}
}

func TestANewGroupNeedsAUsableName(t *testing.T) {
	_, admin, _, _ := aGroup(t)
	for _, name := range []string{"", "   ", strings.Repeat("a", 101)} {
		if code, _ := callJSON(t, "POST", "/api/groups", admin, map[string]string{"name": name}); code != http.StatusBadRequest {
			t.Errorf("name of %d characters: %d, want 400", len(name), code)
		}
	}
}
