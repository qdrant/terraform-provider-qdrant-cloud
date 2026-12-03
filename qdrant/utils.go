package qdrant

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	requestIDTrailerField = "qc-trace-id"
	authorizationMDKey    = "authorization"
)

func grpcClientDialOptions(insecure bool) []grpc.DialOption {
	return []grpc.DialOption{
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
			InsecureSkipVerify: insecure,
		})),
		grpc.WithUserAgent(providerUserAgent()),
	}
}

// getRequestID fetches the humanized Request ID from the provided metadata (or an empty string if not available).
func getRequestID(metadata metadata.MD) string {
	reqIDs := metadata.Get(requestIDTrailerField)
	if len(reqIDs) == 0 {
		return ""
	}
	return fmt.Sprintf(" [%s]", strings.Join(reqIDs, "|"))
}

// getClientConnection creates a client connection from the provided interface.
// The Authorization header is added to every RPC by the connection's per-RPC credentials, so a long
// operation (e.g. waiting for a cluster) picks up a refreshed token when auth = "cli".
// Returns: The connection from the backend API, the context to use, TF Diagnostics.
func getClientConnection(ctx context.Context, m interface{}) (*grpc.ClientConn, context.Context, diag.Diagnostics) {
	clientConfig, ok := m.(*ProviderConfig)
	if !ok {
		return nil, nil, diag.FromErr(fmt.Errorf("error initializing client: provided interface cannot be casted to ClientConfig"))
	}
	if clientConfig.BaseURL == "" {
		return nil, nil, diag.FromErr(fmt.Errorf("error initializing client: provided ClientConfig.BaseURL not set"))
	}
	// Resolve the credentials once up front, so a missing API key or qcloud login is reported
	// before any call is made (for cli auth this also warms the token cache).
	if _, err := clientConfig.authorizationHeader(ctx); err != nil {
		return nil, nil, diag.FromErr(err)
	}
	opts := append(grpcClientDialOptions(clientConfig.Insecure), grpc.WithPerRPCCredentials(providerCredentials{cfg: clientConfig}))
	conn, err := grpc.NewClient(clientConfig.BaseURL, opts...)
	if err != nil {
		return nil, nil, diag.FromErr(fmt.Errorf("error initializing client: cannot create gRPC client: %w", err))
	}
	return conn, ctx, nil
}

// providerCredentials adds the provider's Authorization header to every RPC.
type providerCredentials struct {
	cfg *ProviderConfig
}

var _ credentials.PerRPCCredentials = providerCredentials{}

func (p providerCredentials) GetRequestMetadata(ctx context.Context, _ ...string) (map[string]string, error) {
	authHeader, err := p.cfg.authorizationHeader(ctx)
	if err != nil {
		// Without a status, gRPC would report this as Unavailable.
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}
	return map[string]string{authorizationMDKey: authHeader}, nil
}

// RequireTransportSecurity is true: the connection always uses TLS (insecure only skips verification).
func (providerCredentials) RequireTransportSecurity() bool {
	return true
}

// authorizationHeader returns the full Authorization metadata value for API calls.
func (c *ProviderConfig) authorizationHeader(ctx context.Context) (string, error) {
	if c == nil {
		return "", fmt.Errorf("provider is not configured")
	}
	switch c.AuthMode {
	case authModeCLI:
		if c.CLITokens == nil {
			return "", fmt.Errorf("cli auth is not configured")
		}
		token, err := c.CLITokens.Token(ctx)
		if err != nil {
			return "", err
		}
		return "Bearer " + token, nil
	default:
		if strings.TrimSpace(c.ApiKey) == "" {
			return "", fmt.Errorf("api_key must not be empty")
		}
		return "apikey " + c.ApiKey, nil
	}
}

// getServiceClient creates a gRPC service client of a specific type.
// It handles getting the connection, context, and checking for initial diagnostics.
// Returns: The service client, the enriched context to use, and TF Diagnostics.
func getServiceClient[T any](
	ctx context.Context,
	m interface{},
	newClientFunc func(cc grpc.ClientConnInterface) T,
) (T, context.Context, diag.Diagnostics) {
	apiClientConn, clientCtx, diags := getClientConnection(ctx, m)
	if diags.HasError() {
		var zero T // return zero value for the client
		return zero, nil, diags
	}

	client := newClientFunc(apiClientConn)
	return client, clientCtx, nil
}

// getAccountUUID get the Account ID as UUID, if defined at resouce level that is used, otherwise it fallback to the default on, specified on provider level.
// if no account ID can be found an error will be returned.
func getAccountUUID(d *schema.ResourceData, m interface{}) (uuid.UUID, error) {
	// Get The account ID as UUID from the resource data
	if v, ok := d.GetOk("account_id"); ok {
		id := v.(string)
		if id != "" {
			return uuid.Parse(id)
		}
	}
	// Get From default (if any)
	if id := getDefaultAccountID(m); id != "" {
		return uuid.Parse(id)
	}
	return uuid.Nil, fmt.Errorf("cannot find account ID")
}

// getDefaultAccountID fetches the default account ID from the provided interface (containing the ClientConfig).
func getDefaultAccountID(m interface{}) string {
	clientConfig, ok := m.(*ProviderConfig)
	if !ok {
		return ""
	}
	return clientConfig.AccountID
}

// parseTime parses the provided value and returns it as  (or nil if it cannot be parsed).
// The provided string should be in RCF3339 format.
func parseTime(v string) *timestamppb.Timestamp {
	result, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil
	}
	return timestamppb.New(result)
}

// formatTime formats the provided proto timestamp into a string
// The resulted string will be in RCF3339 format, so it can be parsed with parseTime again.
func formatTime(ts *timestamppb.Timestamp) string {
	if ts == nil {
		return ""
	}
	return ts.AsTime().Format(time.RFC3339)
}

// parseDuration parses the provided value and returns it as  (or nil if it cannot be parsed).
// The provided string should be in Go duration format.
func parseDuration(v string) *durationpb.Duration {
	result, err := time.ParseDuration(v)
	if err != nil {
		return nil
	}
	return durationpb.New(result)
}

// formatDuration formats the provided proto duration into a string
// The resulted string will be in Go duration format, so it can be parsed with parseDuration again.
func formatDuration(d *durationpb.Duration) string {
	if d == nil {
		return ""
	}
	return d.AsDuration().String()
}

// suppressDurationDiff is a DiffSuppressFunc that suppresses diffs for duration strings
// if they are semantically equivalent (e.g., "1h" and "60m").
func suppressDurationDiff(k, old, new string, d *schema.ResourceData) bool {
	oldDuration, err := time.ParseDuration(old)
	if err != nil {
		return false
	}
	newDuration, err := time.ParseDuration(new)
	if err != nil {
		return false
	}
	return oldDuration == newDuration
}

// diffStringSets computes additions and deletions between desired and current.
func diffStringSets(desired, current []string) (toAdd, toDel []string) {
	have := make(map[string]struct{}, len(current))
	want := make(map[string]struct{}, len(desired))
	for _, id := range current {
		have[id] = struct{}{}
	}
	for _, id := range desired {
		want[id] = struct{}{}
	}
	for id := range want {
		if _, ok := have[id]; !ok {
			toAdd = append(toAdd, id)
		}
	}
	for id := range have {
		if _, ok := want[id]; !ok {
			toDel = append(toDel, id)
		}
	}
	return
}

// setToStringSlice converts a Terraform Set/List interface{} to a []string.
func setToStringSlice(v interface{}) []string {
	switch t := v.(type) {
	case *schema.Set:
		raw := t.List()
		if len(raw) == 0 {
			return nil
		}
		out := make([]string, 0, len(raw))
		for _, x := range raw {
			if x == nil {
				continue
			}
			out = append(out, x.(string))
		}
		return out
	case []interface{}:
		out := make([]string, 0, len(t))
		for _, x := range t {
			if x == nil {
				continue
			}
			out = append(out, x.(string))
		}
		return out
	default:
		return nil
	}
}

// intersectStrings returns the intersection of two string slices (order of b preserved).
func intersectStrings(a, b []string) []string {
	set := make(map[string]struct{}, len(a))
	for _, x := range a {
		set[x] = struct{}{}
	}
	var out []string
	for _, y := range b {
		if _, ok := set[y]; ok {
			out = append(out, y)
		}
	}
	return out
}

// getInterfaceSliceFromSchemaValue converts a Terraform schema value (which can be a *schema.Set or []interface{})
// into a []interface{}. This is useful when a schema field can be either TypeList or TypeSet, and the expand
// function expects a []interface{}.
func getInterfaceSliceFromSchemaValue(v interface{}) []interface{} {
	if v == nil {
		return nil
	}
	if s, ok := v.(*schema.Set); ok {
		return s.List()
	}
	if l, ok := v.([]interface{}); ok {
		return l
	}
	return nil // Should not happen if schema types are correctly defined
}

// keyValHashFunc generates a hash for a key-value pair.
func keyValHashFunc(v interface{}) int {
	var buf bytes.Buffer
	m := v.(map[string]interface{})
	fmt.Fprintf(&buf, "%s-", m["key"].(string))
	buf.WriteString(m["value"].(string))
	return schema.HashString(buf.String())
}

// tolerationHashFunc generates a hash for a toleration.
func tolerationHashFunc(v interface{}) int {
	var buf bytes.Buffer
	m := v.(map[string]interface{})

	// Concatenate all fields, handling optional ones gracefully
	if key, ok := m[tolerationKeyFieldName].(string); ok {
		buf.WriteString(key)
	}
	buf.WriteString("-")
	if op, ok := m[tolerationOperatorFieldName].(string); ok {
		buf.WriteString(op)
	}
	buf.WriteString("-")
	if val, ok := m[tolerationValueFieldName].(string); ok {
		buf.WriteString(val)
	}
	buf.WriteString("-")
	if effect, ok := m[tolerationEffectFieldName].(string); ok {
		buf.WriteString(effect)
	}
	buf.WriteString("-")
	if seconds, ok := m[tolerationSecondsFieldName].(int); ok {
		fmt.Fprintf(&buf, "%d", seconds)
	}
	return schema.HashString(buf.String())
}

// topologySpreadConstraintHashFunc generates a hash for a topology spread constraint.
func topologySpreadConstraintHashFunc(v interface{}) int {
	var buf bytes.Buffer
	m := v.(map[string]interface{})
	fmt.Fprintf(&buf, "%d-", m[topologySpreadConstraintMaxSkewFieldName].(int))
	fmt.Fprintf(&buf, "%s-", m[topologySpreadConstraintTopologyKeyFieldName].(string))
	buf.WriteString(m[topologySpreadConstraintWhenUnsatisfiableFieldName].(string))
	return schema.HashString(buf.String())
}

// permissionHashFunc generates a hash for a permission.
func permissionHashFunc(v interface{}) int {
	var buf bytes.Buffer
	m := v.(map[string]interface{})
	buf.WriteString(m["value"].(string)) // Only 'value' is user-configurable and unique for hashing
	return schema.HashString(buf.String())
}
