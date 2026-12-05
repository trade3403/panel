// Package authprotocol is a disconnected, non-privileged protocol candidate.
// It verifies only the synthetic marker action, not permission to execute.
// No service may rely on this candidate before the trust boundary is reviewed.
package authprotocol

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
)

const (
	Action      = "fixture.marker.create"
	Issuer      = "wardpanel.fixture.authz"
	Audience    = "wardpanel.fixture.exec"
	Domain      = "wardpanel/a2-f1/grant/v1\x00"
	MaxRequest  = 512
	MaxGrant    = 2048
	MaxLifetime = 60
	maxTime     = 253402300799
)

var (
	ErrDenied        = errors.New("protocol denied")
	idPattern        = regexp.MustCompile(`^[0-9a-f]{32}$`)
	resourcePattern  = regexp.MustCompile(`^fixture-[0-9a-f]{32}$`)
	digestPattern    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	signaturePattern = regexp.MustCompile(`^[0-9a-f]{128}$`)
)

type Request struct {
	Version    int    `json:"version"`
	Action     string `json:"action"`
	ResourceID string `json:"resource_id"`
	RequestID  string `json:"request_id"`
	Marker     string `json:"marker"`
}

type Claims struct {
	Version    int    `json:"version"`
	KeyID      string `json:"key_id"`
	Issuer     string `json:"issuer"`
	Audience   string `json:"audience"`
	Subject    string `json:"subject"`
	Action     string `json:"action"`
	ResourceID string `json:"resource_id"`
	Generation uint64 `json:"generation"`
	Policy     uint64 `json:"policy"`
	RequestID  string `json:"request_id"`
	Digest     string `json:"digest"`
	Nonce      string `json:"nonce"`
	Issued     int64  `json:"issued_at"`
	Expires    int64  `json:"expires_at"`
}

type Envelope struct {
	Claims    Claims `json:"claims"`
	Signature string `json:"signature"`
}

// TrustedContext must come from an independent trusted identity/resource
// source, NEVER from decoded client claims. This type is not that source.
type TrustedContext struct {
	Subject    string
	ResourceID string
	Generation uint64
	Policy     uint64
	Now        int64
}

type TrustedKey struct {
	ID        string
	PublicKey ed25519.PublicKey
	Revoked   bool
}

// canonicalDecode deliberately accepts one byte representation, not arbitrary
// equivalent JSON. Re-encoding rejects unknown/duplicate fields, alternate
// spellings, missing fields, whitespace, malformed UTF-8 and trailing data.
func canonicalDecode(raw []byte, limit int, dst any) bool {
	if len(raw) == 0 || len(raw) > limit || json.Unmarshal(raw, dst) != nil {
		return false
	}
	canonical, err := json.Marshal(dst)
	return err == nil && bytes.Equal(canonical, raw)
}

func DecodeRequest(raw []byte) (Request, error) {
	var r Request
	if !canonicalDecode(raw, MaxRequest, &r) || r.Version != 1 || r.Action != Action ||
		!resourcePattern.MatchString(r.ResourceID) || !idPattern.MatchString(r.RequestID) || r.Marker != "ready" {
		return Request{}, ErrDenied
	}
	return r, nil
}

func validClaims(c Claims) bool {
	return c.Version == 1 && idPattern.MatchString(c.KeyID) && c.Issuer == Issuer && c.Audience == Audience &&
		idPattern.MatchString(c.Subject) && c.Action == Action && resourcePattern.MatchString(c.ResourceID) &&
		c.Generation != 0 && c.Policy != 0 && idPattern.MatchString(c.RequestID) &&
		digestPattern.MatchString(c.Digest) && idPattern.MatchString(c.Nonce) &&
		c.Issued > 0 && c.Expires <= maxTime && c.Expires > c.Issued && c.Expires-c.Issued <= MaxLifetime
}

func DecodeEnvelope(raw []byte) (Envelope, error) {
	var e Envelope
	if !canonicalDecode(raw, MaxGrant, &e) || !validClaims(e.Claims) || !signaturePattern.MatchString(e.Signature) {
		return Envelope{}, ErrDenied
	}
	return e, nil
}

func RequestDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func signingBytes(c Claims) ([]byte, error) {
	if !validClaims(c) {
		return nil, ErrDenied
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, ErrDenied
	}
	return append([]byte(Domain), raw...), nil
}

// Verify checks a raw envelope and raw request against caller-supplied trusted
// context and one independently selected key. A successful return is ONLY
// cryptographic/context verification; it is not authorization to execute.
// Nonce consumption, policy evaluation and approvals belong to other layers.
func Verify(request, grant []byte, ctx TrustedContext, key TrustedKey) (Claims, error) {
	r, err := DecodeRequest(request)
	if err != nil {
		return Claims{}, ErrDenied
	}
	e, err := DecodeEnvelope(grant)
	if err != nil {
		return Claims{}, ErrDenied
	}
	c := e.Claims
	if key.Revoked || key.ID != c.KeyID || len(key.PublicKey) != ed25519.PublicKeySize ||
		ctx.Now <= 0 || ctx.Now > maxTime || ctx.Now < c.Issued || ctx.Now >= c.Expires ||
		ctx.Subject != c.Subject || ctx.ResourceID != c.ResourceID || ctx.ResourceID != r.ResourceID ||
		ctx.Generation != c.Generation || ctx.Policy != c.Policy ||
		c.RequestID != r.RequestID || c.Action != r.Action || c.Digest != RequestDigest(request) {
		return Claims{}, ErrDenied
	}
	sig, err := hex.DecodeString(e.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Claims{}, ErrDenied
	}
	message, err := signingBytes(c)
	if err != nil || !ed25519.Verify(key.PublicKey, message, sig) {
		return Claims{}, ErrDenied
	}
	return c, nil
}
