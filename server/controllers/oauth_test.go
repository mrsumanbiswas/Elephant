package controllers

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/commandlinecoding/elephant/server/config"
	"github.com/commandlinecoding/elephant/server/repository"
	"github.com/commandlinecoding/elephant/server/services"
)

func TestOAuthLinksOnlyByAVerifiedEmail(t *testing.T) {
	uid := pushUser(t)
	ctx := context.Background()
	email := fmt.Sprintf("oauth-%d@example.com", time.Now().UnixNano())
	if _, err := config.DB.Exec(ctx, "UPDATE users SET email = $2 WHERE id = $1::uuid", uid, email); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewUserRepository()
	id := services.NewSessionID()

	// A profile without a verified address has no Email.
	if _, err := oauthAccount(ctx, repo, "github", &services.OAuthProfile{ID: id}); !errors.Is(err, errOAuthUnverified) {
		t.Fatalf("an unverified sign-in: %v", err)
	}
	u, err := oauthAccount(ctx, repo, "github", &services.OAuthProfile{ID: id, Email: email})
	if err != nil || u.ID != uid {
		t.Fatalf("a verified address: %v %v", u, err)
	}
	// Once linked, the address is no longer needed.
	u, err = oauthAccount(ctx, repo, "github", &services.OAuthProfile{ID: id})
	if err != nil || u.ID != uid {
		t.Fatalf("a linked account: %v %v", u, err)
	}
}
