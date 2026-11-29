package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// SettingKeyCloudflareAccessSettings stores the JSON config for Cloudflare
// Access passwordless login.
const SettingKeyCloudflareAccessSettings = "fork_cloudflare_access_settings"

// CloudflareAccessSettings enables passwordless login for browsers that already
// passed Cloudflare Access. The Access JWT is verified against the team's
// signing keys and the application audience, then matched to a user by email.
type CloudflareAccessSettings struct {
	Enabled bool `json:"enabled"`
	// TeamDomain is the Zero Trust team domain, e.g. "myteam.cloudflareaccess.com".
	TeamDomain string `json:"team_domain"`
	// Audience is the Access application AUD tag(s), comma separated.
	Audience string `json:"audience"`
	// AutoRegister creates a user for an unknown email when registration is enabled.
	AutoRegister bool `json:"auto_register"`
}

// IssuerURL returns the expected JWT issuer for the team domain.
func (c CloudflareAccessSettings) IssuerURL() string {
	return "https://" + normalizeCloudflareTeamDomain(c.TeamDomain)
}

// Audiences returns the configured AUD tags.
func (c CloudflareAccessSettings) Audiences() []string {
	out := make([]string, 0, 2)
	for _, part := range strings.Split(c.Audience, ",") {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func normalizeCloudflareTeamDomain(raw string) string {
	d := strings.TrimSpace(raw)
	d = strings.TrimPrefix(strings.TrimPrefix(d, "https://"), "http://")
	return strings.ToLower(strings.TrimRight(d, "/"))
}

// GetCloudflareAccessSettings returns the saved settings (disabled when unset).
func (s *SettingService) GetCloudflareAccessSettings(ctx context.Context) (*CloudflareAccessSettings, error) {
	value, err := s.settingRepo.GetValue(ctx, SettingKeyCloudflareAccessSettings)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return &CloudflareAccessSettings{}, nil
		}
		return nil, fmt.Errorf("get cloudflare access settings: %w", err)
	}
	settings := &CloudflareAccessSettings{}
	if strings.TrimSpace(value) == "" {
		return settings, nil
	}
	if err := json.Unmarshal([]byte(value), settings); err != nil {
		return &CloudflareAccessSettings{}, nil
	}
	return settings, nil
}

// SetCloudflareAccessSettings validates and saves the settings.
func (s *SettingService) SetCloudflareAccessSettings(ctx context.Context, in *CloudflareAccessSettings) error {
	if in == nil {
		return infraerrors.BadRequest("INVALID_CF_ACCESS_SETTINGS", "settings cannot be nil")
	}
	in.TeamDomain = normalizeCloudflareTeamDomain(in.TeamDomain)
	in.Audience = strings.Join(in.Audiences(), ",")
	if in.TeamDomain != "" && strings.ContainsAny(in.TeamDomain, "/?#@: ") {
		return infraerrors.BadRequest("INVALID_CF_ACCESS_TEAM_DOMAIN", "team domain must be a bare host like myteam.cloudflareaccess.com")
	}
	if in.Enabled {
		if in.TeamDomain == "" {
			return infraerrors.BadRequest("INVALID_CF_ACCESS_TEAM_DOMAIN", "team domain is required when Cloudflare Access login is enabled")
		}
		if in.Audience == "" {
			return infraerrors.BadRequest("INVALID_CF_ACCESS_AUDIENCE", "audience (AUD tag) is required when Cloudflare Access login is enabled")
		}
	}
	data, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("marshal cloudflare access settings: %w", err)
	}
	return s.settingRepo.Set(ctx, SettingKeyCloudflareAccessSettings, string(data))
}

// ResolveTrustedEmailUser returns the user for an email address that an
// upstream identity proxy (Cloudflare Access) has already authenticated.
// With allowRegister, an unknown email is registered through the regular
// OAuth signup path, which still honours registration_enabled.
func (s *AuthService) ResolveTrustedEmailUser(ctx context.Context, email, username string, allowRegister bool) (*User, error) {
	if allowRegister {
		_, user, err := s.LoginOrRegisterOAuth(ctx, email, username)
		return user, err
	}
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		logger.LegacyPrintf("service.auth", "[Auth] Database error during trusted email login: %v", err)
		return nil, ErrServiceUnavailable
	}
	if !user.IsActive() {
		return nil, ErrUserNotActive
	}
	return user, nil
}
