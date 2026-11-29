// Package spire talks to the SPIRE server's admin API and converts its
// protobuf types into plain Go structs that are easy to serve as JSON.
package spire

import (
	"context"
	"time"
)

// Selector is one attribute a workload or agent must have, e.g. unix:uid:1002.
type Selector struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Agent is a SPIRE agent that has completed node attestation.
type Agent struct {
	// ID is the agent's SPIFFE ID, e.g. spiffe://example.org/spire/agent/join_token/<uuid>.
	ID string `json:"id"`

	// AttestationType is the node attestor the agent used, e.g. "join_token".
	AttestationType string `json:"attestationType"`

	// ExpiresAt is when the agent's own X.509 SVID expires.
	ExpiresAt time.Time `json:"expiresAt,omitzero"`

	// Selectors are attributes the node attestor discovered about the agent's machine.
	Selectors []Selector `json:"selectors"`

	// Banned agents are refused by the server until they are deleted.
	Banned bool `json:"banned"`

	// CanReattest reports whether the agent can prove itself again if it loses its identity.
	CanReattest bool `json:"canReattest"`
}

// Entry is a registration entry: a rule mapping selectors to a SPIFFE ID.
type Entry struct {
	ID        string     `json:"id"`
	SpiffeID  string     `json:"spiffeId"`
	ParentID  string     `json:"parentId"`
	Selectors []Selector `json:"selectors"`

	// X509TTLSeconds and JWTTTLSeconds are SVID lifetimes; 0 means "use the server default".
	X509TTLSeconds int32 `json:"x509TtlSeconds"`
	JWTTTLSeconds  int32 `json:"jwtTtlSeconds"`

	// CreatedAt is omitted from JSON when the server didn't report a creation time.
	CreatedAt time.Time `json:"createdAt,omitzero"`
}

// Reader is the read-only view of SPIRE that the HTTP API depends on.
// Tests use a fake implementation instead of a real server.
type Reader interface {
	ListAgents(ctx context.Context) ([]Agent, error)
	ListEntries(ctx context.Context) ([]Entry, error)
}
