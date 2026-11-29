package spire

import (
	"context"
	"fmt"
	"time"

	agentv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/agent/v1"
	entryv1 "github.com/spiffe/spire-api-sdk/proto/spire/api/server/entry/v1"
	"github.com/spiffe/spire-api-sdk/proto/spire/api/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// pageSize is how many items to request per page when listing.
const pageSize = 200

// Client is a Reader backed by a real SPIRE server.
type Client struct {
	conn    *grpc.ClientConn
	agents  agentv1.AgentClient
	entries entryv1.EntryClient
}

// Compile-time check that Client implements Reader.
var _ Reader = (*Client)(nil)

// Dial creates a client for the SPIRE server admin API at socketPath.
//
// The admin API is served over a local Unix socket without TLS; access is
// controlled by who can open the socket file. The connection is created
// lazily, so Dial succeeds even if the server isn't up yet.
func Dial(socketPath string) (*Client, error) {
	conn, err := grpc.NewClient("unix://"+socketPath,
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create SPIRE client for %s: %w", socketPath, err)
	}
	return &Client{
		conn:    conn,
		agents:  agentv1.NewAgentClient(conn),
		entries: entryv1.NewEntryClient(conn),
	}, nil
}

// Close releases the underlying connection.
func (c *Client) Close() error {
	return c.conn.Close()
}

// ListAgents returns every attested agent, following pagination.
func (c *Client) ListAgents(ctx context.Context) ([]Agent, error) {
	var out []Agent
	token := ""
	for {
		resp, err := c.agents.ListAgents(ctx, &agentv1.ListAgentsRequest{PageSize: pageSize, PageToken: token})
		if err != nil {
			return nil, fmt.Errorf("list agents: %w", err)
		}
		for _, a := range resp.GetAgents() {
			out = append(out, agentFromProto(a))
		}
		if token = resp.GetNextPageToken(); token == "" {
			return out, nil
		}
	}
}

// ListEntries returns every registration entry, following pagination.
func (c *Client) ListEntries(ctx context.Context) ([]Entry, error) {
	var out []Entry
	token := ""
	for {
		resp, err := c.entries.ListEntries(ctx, &entryv1.ListEntriesRequest{PageSize: pageSize, PageToken: token})
		if err != nil {
			return nil, fmt.Errorf("list entries: %w", err)
		}
		for _, e := range resp.GetEntries() {
			out = append(out, entryFromProto(e))
		}
		if token = resp.GetNextPageToken(); token == "" {
			return out, nil
		}
	}
}

// agentFromProto converts the SDK's agent type into our JSON-friendly struct.
func agentFromProto(a *types.Agent) Agent {
	return Agent{
		ID:              idString(a.GetId()),
		AttestationType: a.GetAttestationType(),
		ExpiresAt:       unixTime(a.GetX509SvidExpiresAt()),
		Selectors:       selectorsFromProto(a.GetSelectors()),
		Banned:          a.GetBanned(),
		CanReattest:     a.GetCanReattest(),
	}
}

// entryFromProto converts the SDK's entry type into our JSON-friendly struct.
func entryFromProto(e *types.Entry) Entry {
	return Entry{
		ID:             e.GetId(),
		SpiffeID:       idString(e.GetSpiffeId()),
		ParentID:       idString(e.GetParentId()),
		Selectors:      selectorsFromProto(e.GetSelectors()),
		X509TTLSeconds: e.GetX509SvidTtl(),
		JWTTTLSeconds:  e.GetJwtSvidTtl(),
		CreatedAt:      unixTime(e.GetCreatedAt()),
	}
}

// selectorsFromProto always returns a non-nil slice so JSON shows [] rather than null.
func selectorsFromProto(in []*types.Selector) []Selector {
	out := make([]Selector, 0, len(in))
	for _, s := range in {
		out = append(out, Selector{Type: s.GetType(), Value: s.GetValue()})
	}
	return out
}

// idString renders a SPIFFE ID message as "spiffe://<trust domain><path>".
func idString(id *types.SPIFFEID) string {
	if id == nil || id.GetTrustDomain() == "" {
		return ""
	}
	return "spiffe://" + id.GetTrustDomain() + id.GetPath()
}

// unixTime converts seconds since the epoch, treating 0 as "not set".
func unixTime(sec int64) time.Time {
	if sec == 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0).UTC()
}
