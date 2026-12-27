package db

import (
	"context"
	"testing"
	"time"

	"tutor-mcp/models"
)

func TestAuthCodeExpiryUsesUTC(t *testing.T) {
	s := institutionTestStore(t)
	ctx := context.Background()
	scope := seedInstitutionOwner(t, s, "tz-owner")
	if _, err := s.exec(ctx, `UPDATE users SET email = 'tz@tz-owner.test', normalized_email = 'tz@tz-owner.test', password_hash = 'hash', email_verified_at = ?, identity_mode = 'email' WHERE id = ?`, time.Now().UTC(), scope.UserID); err != nil {
		t.Fatal(err)
	}
	principal, err := s.GetPrincipal(ctx, scope, []string{models.OAuthScopeFormationRead, models.OAuthScopeFormationWrite})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateOAuthClient(ctx, "tz-client", "TZ", `["https://client.test/callback"]`); err != nil {
		t.Fatal(err)
	}
	zone := time.FixedZone("MST", -7*60*60)
	expires := time.Now().In(zone).Add(time.Minute)
	if err := s.CreateAuthCodeForPrincipal(ctx, "tz-code", principal, "challenge", "S256", "tz-client", "https://client.test/callback", testOAuthResource, "formation:read formation:write", expires); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetAuthCode(ctx, "tz-code", "tz-client"); err != nil {
		t.Fatalf("a freshly issued code from a UTC-7 server was rejected: %v", err)
	}
}
