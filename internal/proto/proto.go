// Package proto defines the messages exchanged by the server and the launchers.
package proto

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
)

// Paths, headers and close codes.
const (
	LauncherPath  = "/api/launcher"
	EtagHeader    = "Braise-Etag"    // state already held by the launcher
	VersionHeader = "Braise-Version" // launcher release
	OnceHeader    = "Braise-Once"    // one reading for a one-off task, then goodbye

	CloseRevoked  = 4401 // the token was revoked: forget the local copy
	CloseReplaced = 4409 // another launcher took over with the same token

	// Refusal codes sent with a 401 before the WebSocket opens.
	TokenRevoked = "revoked"
	TokenUnknown = "unknown"
)

// Var is one variable at one version.
type Var struct {
	Name    string `json:"n"`
	Value   string `json:"v"`
	Version int64  `json:"id"`
	Hot     bool   `json:"hot,omitempty"`
	Gone    bool   `json:"gone,omitempty"` // removed: kept in the list so that it can be refused
}

// Plan is the next restart, with everything needed to do it without the server.
type Plan struct {
	At   int64 `json:"at"` // Unix milliseconds
	Vars []Var `json:"vars"`
}

// State is everything a launcher needs. It is always complete.
type State struct {
	App  string `json:"app"`
	Vars []Var  `json:"vars"`
	Plan *Plan  `json:"plan,omitempty"`
}

// Etag identifies the content of a state.
func (s *State) Etag() string {
	b, _ := json.Marshal(s)
	sum := sha256.Sum256(b)
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// Down is a message from the server. State is absent when the launcher is up to date.
type Down struct {
	Now   int64  `json:"now"` // server time, Unix milliseconds
	State *State `json:"state,omitempty"`
}

// Kinds of reports.
const (
	Started   = "started"   // the process was started with these versions
	Delivered = "delivered" // the hot file holds these versions
	Confirmed = "confirmed" // the application says it uses these versions
	Rejected  = "rejected"  // the application failed with these versions
)

// Up is a report from a launcher. Reason never holds a value.
type Up struct {
	Kind     string  `json:"kind"`
	Versions []int64 `json:"versions"`
	Reason   string  `json:"reason,omitempty"`
	At       int64   `json:"at,omitempty"` // when the process started, Unix milliseconds
}
