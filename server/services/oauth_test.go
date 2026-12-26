package services

import "testing"

func TestOAuthKeepsOnlyVerifiedEmails(t *testing.T) {
	if got := verifiedPrimary([]githubEmail{{Email: "a@x", Primary: true}, {Email: "b@x", Verified: true}}); got != "" {
		t.Errorf("an unverified primary address was used: %q", got)
	}
	if got := verifiedPrimary([]githubEmail{{Email: "a@x", Primary: true, Verified: true}}); got != "a@x" {
		t.Errorf("got %q", got)
	}
	p, err := googleUser{ID: "1", Email: "a@x"}.profile()
	if err != nil || p.Email != "" {
		t.Errorf("unverified google address: %+v %v", p, err)
	}
}
