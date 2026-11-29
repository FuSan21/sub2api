package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	cfAccessJWTHeader  = "Cf-Access-Jwt-Assertion"
	cfAccessJWTCookie  = "CF_Authorization"
	cfAccessJWKSTTL    = time.Hour
	cfAccessJWKSMinGap = time.Minute
	cfAccessClockSkew  = 60 * time.Second
)

// cfAccessLoginResponse is returned when Cloudflare Access login does not
// apply (disabled, no/invalid JWT, unknown user). The frontend treats it as
// "fall back to the normal login form"; Reason is for diagnostics only.
type cfAccessLoginResponse struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

type cfAccessClaims struct {
	Email string `json:"email"`
	Type  string `json:"type"`
	jwt.RegisteredClaims
}

type cfAccessJWKSCache struct {
	mu        sync.Mutex
	url       string
	set       *oidcJWKSet
	fetchedAt time.Time
}

var cfAccessKeys = &cfAccessJWKSCache{}

// get returns the cached key set, refetching when stale or when forceRefresh
// is set (a kid miss after key rotation) and the last fetch is old enough.
func (c *cfAccessJWKSCache) get(ctx context.Context, url string, forceRefresh bool) (*oidcJWKSet, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	age := time.Since(c.fetchedAt)
	fresh := c.set != nil && c.url == url && age < cfAccessJWKSTTL
	if fresh && (!forceRefresh || age < cfAccessJWKSMinGap) {
		return c.set, nil
	}
	set, err := oidcFetchJWKSet(ctx, url)
	if err != nil {
		if c.set != nil && c.url == url {
			return c.set, nil // keep serving the last good keys on transient failure
		}
		return nil, err
	}
	c.url, c.set, c.fetchedAt = url, set, time.Now()
	return set, nil
}

// cfAccessVerify validates a Cloudflare Access JWT and returns its claims.
// The token is untrusted input (the origin is also reachable directly on the
// LAN), so signature, issuer, audience and expiry are all enforced.
func cfAccessVerify(ctx context.Context, cfg service.CloudflareAccessSettings, raw string) (*cfAccessClaims, error) {
	issuer := cfg.IssuerURL()
	audiences := cfg.Audiences()
	if len(audiences) == 0 {
		return nil, errors.New("no audience configured")
	}
	certsURL := issuer + "/cdn-cgi/access/certs"

	parse := func(forceRefresh bool) (*cfAccessClaims, error) {
		keys, err := cfAccessKeys.get(ctx, certsURL, forceRefresh)
		if err != nil {
			return nil, err
		}
		claims := &cfAccessClaims{}
		_, err = jwt.ParseWithClaims(raw, claims,
			func(token *jwt.Token) (any, error) {
				kid, _ := token.Header["kid"].(string)
				return oidcFindPublicKey(keys, strings.TrimSpace(kid), token.Method.Alg())
			},
			jwt.WithValidMethods([]string{"RS256"}),
			jwt.WithIssuer(issuer),
			jwt.WithExpirationRequired(),
			jwt.WithLeeway(cfAccessClockSkew),
		)
		if err != nil {
			return nil, err
		}
		return claims, nil
	}

	claims, err := parse(false)
	if err != nil && errors.Is(err, jwt.ErrTokenUnverifiable) {
		claims, err = parse(true) // signing key may have rotated
	}
	if err != nil {
		return nil, err
	}

	audOK := false
	for _, want := range audiences {
		if containsString(claims.Audience, want) {
			audOK = true
			break
		}
	}
	if !audOK {
		return nil, fmt.Errorf("audience mismatch")
	}
	return claims, nil
}

// CloudflareAccessLogin signs the browser in using the identity Cloudflare
// Access already established for this request.
// POST /api/v1/auth/cf-access/login
func (h *AuthHandler) CloudflareAccessLogin(c *gin.Context) {
	if h.settingSvc == nil {
		response.Success(c, cfAccessLoginResponse{Reason: "disabled"})
		return
	}
	settings, err := h.settingSvc.GetCloudflareAccessSettings(c.Request.Context())
	if err != nil || settings == nil || !settings.Enabled {
		response.Success(c, cfAccessLoginResponse{Reason: "disabled"})
		return
	}
	cfg := *settings

	raw := strings.TrimSpace(c.GetHeader(cfAccessJWTHeader))
	if raw == "" {
		if cookie, err := c.Cookie(cfAccessJWTCookie); err == nil {
			raw = strings.TrimSpace(cookie)
		}
	}
	if raw == "" {
		response.Success(c, cfAccessLoginResponse{Reason: "no_token"})
		return
	}

	claims, err := cfAccessVerify(c.Request.Context(), cfg, raw)
	if err != nil {
		slog.Warn("cf_access_jwt_rejected", "error", err)
		response.Success(c, cfAccessLoginResponse{Reason: "invalid_token"})
		return
	}
	email := strings.TrimSpace(claims.Email)
	if email == "" { // service tokens carry common_name, not a user email
		response.Success(c, cfAccessLoginResponse{Reason: "no_email"})
		return
	}
	if _, err := mail.ParseAddress(email); err != nil {
		response.Success(c, cfAccessLoginResponse{Reason: "no_email"})
		return
	}

	username := email
	if at := strings.IndexByte(email, '@'); at > 0 {
		username = email[:at]
	}
	user, err := h.authService.ResolveTrustedEmailUser(c.Request.Context(), email, username, cfg.AutoRegister)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) || errors.Is(err, service.ErrRegDisabled) {
			response.Success(c, cfAccessLoginResponse{Reason: "unknown_user"})
			return
		}
		response.Success(c, cfAccessLoginResponse{Reason: strings.ToLower(infraerrors.Reason(err))})
		return
	}

	if err := h.ensureBackendModeAllowsUser(c.Request.Context(), user); err != nil {
		response.Success(c, cfAccessLoginResponse{Reason: "backend_mode"})
		return
	}

	if h.totpService != nil && h.settingSvc.IsTotpEnabled(c.Request.Context()) && user.TotpEnabled {
		tempToken, err := h.totpService.CreateLoginSession(c.Request.Context(), user.ID, user.Email)
		if err != nil {
			response.InternalError(c, "Failed to create 2FA session")
			return
		}
		response.Success(c, TotpLoginResponse{
			Requires2FA:     true,
			TempToken:       tempToken,
			UserEmailMasked: service.MaskEmail(user.Email),
		})
		return
	}

	h.authService.RecordSuccessfulLogin(c.Request.Context(), user.ID)
	h.respondWithTokenPair(c, user)
}
