package qdrant

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/testdata"

	qcCluster "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/cluster/v1"
)

// startAuthCapturingServer starts a TLS gRPC server (self-signed, so the client needs insecure = true)
// and returns its address and the Authorization values it received, one per RPC.
func startAuthCapturingServer(t *testing.T) (string, func() []string) {
	t.Helper()

	creds, err := credentials.NewServerTLSFromFile(testdata.Path("x509/server1_cert.pem"), testdata.Path("x509/server1_key.pem"))
	require.NoError(t, err)

	var mu sync.Mutex
	var seen []string
	srv := grpc.NewServer(grpc.Creds(creds), grpc.UnaryInterceptor(func(
		ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
	) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		mu.Lock()
		seen = append(seen, md.Get(authorizationMDKey)...)
		mu.Unlock()
		return handler(ctx, req)
	}))
	qcCluster.RegisterClusterServiceServer(srv, &qcCluster.UnimplementedClusterServiceServer{})

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	return lis.Addr().String(), func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), seen...)
	}
}

func TestGetClientConnection_CLIAuthRefreshesPerRPC(t *testing.T) {
	t.Parallel()

	addr, seen := startAuthCapturingServer(t)

	calls := 0
	src := newCLITokenSource(addr)
	src.run = func(context.Context, string, ...string) ([]byte, error) {
		calls++
		// Expires within the skew: every RPC needs a new token, as in a long cluster wait.
		return []byte(fmt.Sprintf(`{"access_token":"tok-%d","expiry":%q}`, calls, time.Now().UTC().Format(time.RFC3339))), nil
	}
	cfg := &ProviderConfig{AuthMode: authModeCLI, BaseURL: addr, Insecure: true, CLITokens: src}

	conn, clientCtx, diags := getClientConnection(context.Background(), cfg)
	require.False(t, diags.HasError(), "%v", diags)
	t.Cleanup(func() { _ = conn.Close() })

	client := qcCluster.NewClusterServiceClient(conn)
	for range 2 {
		_, err := client.ListClusters(clientCtx, &qcCluster.ListClustersRequest{AccountId: "00000000-0000-0000-0000-000000000001"})
		require.Equal(t, codes.Unimplemented, status.Code(err), "%v", err)
	}

	// tok-1 was fetched by getClientConnection's up-front check; each RPC then fetched its own.
	assert.Equal(t, []string{"Bearer tok-2", "Bearer tok-3"}, seen())
}

func TestGetClientConnection_APIKeySentOncePerRPC(t *testing.T) {
	t.Parallel()

	addr, seen := startAuthCapturingServer(t)
	cfg := &ProviderConfig{AuthMode: authModeAPIKey, ApiKey: "secret", BaseURL: addr, Insecure: true}

	conn, clientCtx, diags := getClientConnection(context.Background(), cfg)
	require.False(t, diags.HasError(), "%v", diags)
	t.Cleanup(func() { _ = conn.Close() })

	_, err := qcCluster.NewClusterServiceClient(conn).ListClusters(clientCtx, &qcCluster.ListClustersRequest{AccountId: "00000000-0000-0000-0000-000000000001"})
	require.Equal(t, codes.Unimplemented, status.Code(err), "%v", err)

	assert.Equal(t, []string{"apikey secret"}, seen())
}

func TestGetClientConnection_CLIAuthErrorIsReportedUpFront(t *testing.T) {
	t.Parallel()

	src := newCLITokenSource("")
	src.run = func(context.Context, string, ...string) ([]byte, error) {
		return nil, fmt.Errorf(`qcloud auth token failed: not logged in — run "qcloud auth login"`)
	}
	cfg := &ProviderConfig{AuthMode: authModeCLI, BaseURL: "127.0.0.1:1", CLITokens: src}

	_, _, diags := getClientConnection(context.Background(), cfg)
	require.True(t, diags.HasError())
	assert.Contains(t, diags[0].Summary, "not logged in")
}
