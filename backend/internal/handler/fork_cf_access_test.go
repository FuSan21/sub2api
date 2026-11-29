package handler

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"math/big"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestCloudflareAccessVerify(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	cfg := service.CloudflareAccessSettings{Enabled: true, TeamDomain: "team.cloudflareaccess.com", Audience: "aud-a, aud-b"}
	issuer := cfg.IssuerURL()

	// Preload the key cache so the test never hits the network.
	cfAccessKeys = &cfAccessJWKSCache{
		url: issuer + "/cdn-cgi/access/certs",
		set: &oidcJWKSet{Keys: []oidcJWK{{
			Kty: "RSA", Kid: "k1", Alg: "RS256", Use: "sig",
			N: base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			E: base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}},
		fetchedAt: time.Now(),
	}
	t.Cleanup(func() { cfAccessKeys = &cfAccessJWKSCache{} })

	sign := func(k *rsa.PrivateKey, iss string, aud []string, exp time.Time) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, cfAccessClaims{
			Email: "user@example.com",
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    iss,
				Audience:  aud,
				ExpiresAt: jwt.NewNumericDate(exp),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		})
		tok.Header["kid"] = "k1"
		s, err := tok.SignedString(k)
		require.NoError(t, err)
		return s
	}
	future := time.Now().Add(time.Hour)
	ctx := context.Background()

	claims, err := cfAccessVerify(ctx, cfg, sign(key, issuer, []string{"aud-b"}, future))
	require.NoError(t, err)
	require.Equal(t, "user@example.com", claims.Email)

	for name, raw := range map[string]string{
		"wrong audience": sign(key, issuer, []string{"other"}, future),
		"wrong issuer":   sign(key, "https://evil.cloudflareaccess.com", []string{"aud-a"}, future),
		"expired":        sign(key, issuer, []string{"aud-a"}, time.Now().Add(-time.Hour)),
		"forged":         sign(otherKey, issuer, []string{"aud-a"}, future),
		"garbage":        "not-a-jwt",
	} {
		_, err := cfAccessVerify(ctx, cfg, raw)
		require.Error(t, err, name)
	}
}
