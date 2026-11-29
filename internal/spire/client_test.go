package spire

import (
	"testing"
	"time"

	"github.com/spiffe/spire-api-sdk/proto/spire/api/types"
)

func TestEntryFromProto(t *testing.T) {
	in := &types.Entry{
		Id:          "e1",
		SpiffeId:    &types.SPIFFEID{TrustDomain: "example.org", Path: "/client"},
		ParentId:    &types.SPIFFEID{TrustDomain: "example.org", Path: "/agent"},
		Selectors:   []*types.Selector{{Type: "unix", Value: "uid:1002"}},
		X509SvidTtl: 60,
		CreatedAt:   1700000000,
	}

	got := entryFromProto(in)

	if got.SpiffeID != "spiffe://example.org/client" {
		t.Errorf("SpiffeID = %q", got.SpiffeID)
	}
	if got.ParentID != "spiffe://example.org/agent" {
		t.Errorf("ParentID = %q", got.ParentID)
	}
	if len(got.Selectors) != 1 || got.Selectors[0] != (Selector{Type: "unix", Value: "uid:1002"}) {
		t.Errorf("Selectors = %+v", got.Selectors)
	}
	if got.X509TTLSeconds != 60 {
		t.Errorf("X509TTLSeconds = %d, want 60", got.X509TTLSeconds)
	}
	if got.JWTTTLSeconds != 0 {
		t.Errorf("JWTTTLSeconds = %d, want 0 (server default)", got.JWTTTLSeconds)
	}
	if !got.CreatedAt.Equal(time.Unix(1700000000, 0)) {
		t.Errorf("CreatedAt = %s", got.CreatedAt)
	}
}

func TestAgentFromProto(t *testing.T) {
	in := &types.Agent{
		Id:                &types.SPIFFEID{TrustDomain: "example.org", Path: "/spire/agent/join_token/abc"},
		AttestationType:   "join_token",
		X509SvidExpiresAt: 1700003600,
	}

	got := agentFromProto(in)

	if got.ID != "spiffe://example.org/spire/agent/join_token/abc" {
		t.Errorf("ID = %q", got.ID)
	}
	if got.AttestationType != "join_token" || got.CanReattest || got.Banned {
		t.Errorf("unexpected agent fields: %+v", got)
	}
	if got.Selectors == nil {
		t.Error("Selectors should be an empty slice, not nil, so JSON renders []")
	}
}

func TestIDStringHandlesMissingID(t *testing.T) {
	if got := idString(nil); got != "" {
		t.Errorf("idString(nil) = %q, want empty", got)
	}
}

func TestUnixTimeZeroMeansUnset(t *testing.T) {
	if got := unixTime(0); !got.IsZero() {
		t.Errorf("unixTime(0) = %s, want zero time", got)
	}
}
