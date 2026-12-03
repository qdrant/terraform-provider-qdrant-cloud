package qdrant

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseQcloudAuthTokenJSON(t *testing.T) {
	t.Parallel()

	tok, exp, err := parseQcloudAuthTokenJSON([]byte(`{"access_token":"tok","token_type":"Bearer","scope":"manage"}`))
	require.NoError(t, err)
	assert.Equal(t, "tok", tok)
	assert.True(t, exp.IsZero())

	tok, exp, err = parseQcloudAuthTokenJSON([]byte(`{"access_token":"tok","token_type":"Bearer","expiry":"2030-01-02T03:04:05Z"}`))
	require.NoError(t, err)
	assert.Equal(t, "tok", tok)
	assert.Equal(t, time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC), exp.UTC())

	_, _, err = parseQcloudAuthTokenJSON([]byte(`{}`))
	require.Error(t, err)

	_, _, err = parseQcloudAuthTokenJSON([]byte(``))
	require.Error(t, err)
}

func TestQcloudEndpoint(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"":                                      "",
		"grpc.cloud.qdrant.io":                  "grpc.cloud.qdrant.io:443",
		" grpc.cloud.qdrant.io ":                "grpc.cloud.qdrant.io:443",
		"grpc.cloud.qdrant.io:443":              "grpc.cloud.qdrant.io:443",
		"grpc.development-cloud.qdrant.io:8443": "grpc.development-cloud.qdrant.io:8443",
		"localhost:50051":                       "localhost:50051",
		"::1":                                   "[::1]:443",
		"[::1]":                                 "[::1]:443",
		"[::1]:9000":                            "[::1]:9000",
	} {
		assert.Equal(t, want, qcloudEndpoint(in), "input %q", in)
	}
}

func TestCLITokenSource_UsesQcloudExpiry(t *testing.T) {
	t.Parallel()

	calls := 0
	src := newCLITokenSource("")
	src.run = func(context.Context, string, ...string) ([]byte, error) {
		calls++
		// The JWT says 1h, qcloud says 30s: qcloud's expiry wins, so the token is refetched.
		jwt := fakeJWT(t, time.Now().Add(time.Hour).Unix())
		expiry := time.Now().Add(30 * time.Second).UTC().Format(time.RFC3339)
		return []byte(fmt.Sprintf(`{"access_token":%q,"expiry":%q}`, jwt, expiry)), nil
	}

	_, err := src.Token(context.Background())
	require.NoError(t, err)
	_, err = src.Token(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, calls)
}

func TestCLITokenSource_CachesUntilExpiry(t *testing.T) {
	t.Parallel()

	calls := 0
	exp := time.Now().Add(10 * time.Minute).Unix()
	token := fakeJWT(t, exp)

	src := newCLITokenSource("grpc.cloud.qdrant.io") // provider's default api_url has no port
	src.run = func(_ context.Context, name string, args ...string) ([]byte, error) {
		calls++
		assert.Equal(t, "qcloud", name)
		assert.Equal(t, []string{"auth", "token", "--json", "--endpoint", "grpc.cloud.qdrant.io:443"}, args)
		return []byte(fmt.Sprintf(`{"access_token":%q,"token_type":"Bearer","scope":"manage"}`, token)), nil
	}

	got1, err := src.Token(context.Background())
	require.NoError(t, err)
	got2, err := src.Token(context.Background())
	require.NoError(t, err)

	assert.Equal(t, token, got1)
	assert.Equal(t, token, got2)
	assert.Equal(t, 1, calls)
}

func TestCLITokenSource_RefetchesNearExpiry(t *testing.T) {
	t.Parallel()

	calls := 0
	exp := time.Now().Add(30 * time.Second).Unix() // within cliTokenSkew
	token := fakeJWT(t, exp)

	src := newCLITokenSource("")
	src.run = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		calls++
		assert.Equal(t, []string{"auth", "token", "--json"}, args)
		return []byte(fmt.Sprintf(`{"access_token":%q}`, token)), nil
	}

	_, err := src.Token(context.Background())
	require.NoError(t, err)
	_, err = src.Token(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, calls)
}

func TestProviderConfig_AuthorizationHeader(t *testing.T) {
	t.Parallel()

	apiCfg := &ProviderConfig{AuthMode: authModeAPIKey, ApiKey: "secret"}
	h, err := apiCfg.authorizationHeader(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "apikey secret", h)

	src := newCLITokenSource("")
	src.run = func(context.Context, string, ...string) ([]byte, error) {
		return []byte(`{"access_token":"oauth-tok"}`), nil
	}
	cliCfg := &ProviderConfig{AuthMode: authModeCLI, CLITokens: src}
	h, err = cliCfg.authorizationHeader(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "Bearer oauth-tok", h)
}

func TestProviderCredentials_FetchesTokenPerRPC(t *testing.T) {
	t.Parallel()

	calls := 0
	src := newCLITokenSource("")
	src.run = func(context.Context, string, ...string) ([]byte, error) {
		calls++
		// Already within the skew: every RPC must ask for a fresh token.
		return []byte(fmt.Sprintf(`{"access_token":"tok-%d","expiry":%q}`, calls, time.Now().UTC().Format(time.RFC3339))), nil
	}
	creds := providerCredentials{cfg: &ProviderConfig{AuthMode: authModeCLI, CLITokens: src}}
	assert.True(t, creds.RequireTransportSecurity())

	md, err := creds.GetRequestMetadata(context.Background())
	require.NoError(t, err)
	assert.Equal(t, map[string]string{authorizationMDKey: "Bearer tok-1"}, md)

	md, err = creds.GetRequestMetadata(context.Background())
	require.NoError(t, err)
	assert.Equal(t, map[string]string{authorizationMDKey: "Bearer tok-2"}, md)

	apiCreds := providerCredentials{cfg: &ProviderConfig{AuthMode: authModeAPIKey, ApiKey: "secret"}}
	md, err = apiCreds.GetRequestMetadata(context.Background())
	require.NoError(t, err)
	assert.Equal(t, map[string]string{authorizationMDKey: "apikey secret"}, md)
}

func fakeJWT(t *testing.T, exp int64) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	payload, err := json.Marshal(map[string]int64{"exp": exp})
	require.NoError(t, err)
	body := base64.RawURLEncoding.EncodeToString(payload)
	return header + "." + body + ".sig"
}
