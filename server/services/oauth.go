package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/commandlinecoding/elephant/server/config"
)

type OAuthProfile struct {
	ID string
	// Email is empty unless the provider has verified it.
	Email string
	Name  string
}

func GenerateStateToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

func ProcessCallback(ctx context.Context, provider, code string) (*OAuthProfile, error) {
	switch provider {
	case "google":
		return fetchGoogleUser(ctx, code)
	case "github":
		return fetchGithubUser(ctx, code)
	default:
		return nil, fmt.Errorf("unsupported provider context")
	}
}

// googleUser is what Google says about the person signing in.
type googleUser struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
}

// profile keeps the email only if Google has verified it.
func (u googleUser) profile() (*OAuthProfile, error) {
	if u.ID == "" {
		return nil, fmt.Errorf("google didn't say who signed in")
	}
	p := &OAuthProfile{ID: u.ID, Name: u.Name}
	if u.VerifiedEmail {
		p.Email = u.Email
	}
	return p, nil
}

func fetchGoogleUser(ctx context.Context, code string) (*OAuthProfile, error) {
	tok, err := config.GoogleConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("google token exchange failed: %w", err)
	}

	client := config.GoogleConfig.Client(ctx, tok)
	var user googleUser
	if err := getJSON(client, "https://www.googleapis.com/oauth2/v2/userinfo", &user); err != nil {
		return nil, fmt.Errorf("failed fetching google user data: %w", err)
	}
	return user.profile()
}

// githubEmail is one of the addresses on a GitHub account.
type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

// verifiedPrimary is the account's primary address if GitHub has verified it,
// or empty.
func verifiedPrimary(emails []githubEmail) string {
	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email
		}
	}
	return ""
}

func fetchGithubUser(ctx context.Context, code string) (*OAuthProfile, error) {
	tok, err := config.GithubConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("github token exchange failed: %w", err)
	}

	client := config.GithubConfig.Client(ctx, tok)
	var user struct {
		ID    json.Number `json:"id"`
		Name  string      `json:"name"`
		Login string      `json:"login"`
	}
	if err := getJSON(client, "https://api.github.com/user", &user); err != nil {
		return nil, fmt.Errorf("failed fetching github user data: %w", err)
	}
	if user.ID == "" {
		return nil, fmt.Errorf("github didn't say who signed in")
	}
	profile := &OAuthProfile{ID: user.ID.String(), Name: user.Name}
	if profile.Name == "" {
		profile.Name = user.Login
	}

	// The address on the public profile doesn't say whether it is verified, so
	// only the address list is used. Without it, only an account that is
	// already linked can sign in.
	var emails []githubEmail
	if err := getJSON(client, "https://api.github.com/user/emails", &emails); err != nil {
		log.Printf("oauth: couldn't list github emails: %v", err)
	}
	profile.Email = verifiedPrimary(emails)
	return profile, nil
}

// getJSON reads a successful JSON answer into out.
func getJSON(client *http.Client, url string, out any) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
