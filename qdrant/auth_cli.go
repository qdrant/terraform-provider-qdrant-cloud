package qdrant

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	authModeAPIKey = "api_key"
	authModeCLI    = "cli"

	defaultQcloudBinary = "qcloud"
	cliTokenSkew        = 60 * time.Second
	defaultGRPCPort     = "443"
)

// qcloudEndpoint returns endpoint in the host:port form qcloud stores its OAuth sessions under.
// qcloud looks up the session of `qcloud auth login` by an exact match on the endpoint, and its
// default is "grpc.cloud.qdrant.io:443", while the provider's api_url default has no port.
func qcloudEndpoint(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	if _, _, err := net.SplitHostPort(endpoint); err == nil {
		return endpoint
	}
	return net.JoinHostPort(strings.Trim(endpoint, "[]"), defaultGRPCPort)
}

// cliTokenSource fetches short-lived OAuth access tokens via `qcloud auth token --json`.
// Tokens are cached until near JWT expiry (or for a short TTL if exp is unavailable).
type cliTokenSource struct {
	binary   string
	endpoint string

	mu     sync.Mutex
	token  string
	expiry time.Time

	// run is overridden in tests. Defaults to exec.CommandContext.
	run func(ctx context.Context, name string, args ...string) ([]byte, error)
}

func newCLITokenSource(endpoint string) *cliTokenSource {
	return &cliTokenSource{
		binary:   defaultQcloudBinary,
		endpoint: qcloudEndpoint(endpoint),
		run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			cmd := exec.CommandContext(ctx, name, args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				msg := strings.TrimSpace(stderr.String())
				if msg == "" {
					msg = err.Error()
				}
				return nil, fmt.Errorf("qcloud auth token failed: %s", msg)
			}
			return stdout.Bytes(), nil
		},
	}
}

// Token returns a cached access token, or runs `qcloud auth token` when it is missing or about to
// expire. The lock is held while qcloud runs on purpose: concurrent resources wait for one refresh
// instead of each starting their own qcloud process.
func (s *cliTokenSource) Token(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	if s.token != "" && now.Before(s.expiry.Add(-cliTokenSkew)) {
		return s.token, nil
	}

	args := []string{"auth", "token", "--json"}
	if s.endpoint != "" {
		args = append(args, "--endpoint", s.endpoint)
	}

	out, err := s.run(ctx, s.binary, args...)
	if err != nil {
		return "", err
	}

	token, expiry, err := parseQcloudAuthTokenJSON(out)
	if err != nil {
		return "", err
	}

	s.token = token
	if !expiry.IsZero() {
		s.expiry = expiry
	} else if exp, ok := jwtExpiry(token); ok {
		s.expiry = exp
	} else {
		// Auth0 access tokens are typically 1h; refresh conservatively without JWT exp.
		s.expiry = now.Add(30 * time.Minute)
	}
	return s.token, nil
}

type qcloudAuthTokenJSON struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	// Expiry is set by qcloud when the session knows it; zero otherwise.
	Expiry time.Time `json:"expiry"`
}

// parseQcloudAuthTokenJSON returns the access token and, when qcloud reports it, its expiry.
func parseQcloudAuthTokenJSON(out []byte) (string, time.Time, error) {
	out = bytes.TrimSpace(out)
	if len(out) == 0 {
		return "", time.Time{}, fmt.Errorf("qcloud auth token returned empty output")
	}

	var payload qcloudAuthTokenJSON
	if err := json.Unmarshal(out, &payload); err != nil {
		return "", time.Time{}, fmt.Errorf("parse qcloud auth token JSON: %w", err)
	}
	token := strings.TrimSpace(payload.AccessToken)
	if token == "" {
		return "", time.Time{}, fmt.Errorf("qcloud auth token JSON missing access_token")
	}
	return token, payload.Expiry, nil
}

func jwtExpiry(token string) (time.Time, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, false
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Exp == 0 {
		return time.Time{}, false
	}
	return time.Unix(claims.Exp, 0), true
}
