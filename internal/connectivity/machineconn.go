package connectivity

import (
	"context"
	"fmt"
	"io"
	"net/url"

	"github.com/xconnio/deskconn/internal/common"
	"github.com/xconnio/xconn/bindings/go"
	"github.com/xconnio/xconn/bindings/go/auth"
)

// Standalone URL schemes: yamux://host:port (TCP, without TLS), quic://host:port, or
// https://host:port[/path] for WebTransport.
const (
	SchemeYamux        = "yamux"
	SchemeQUIC         = "quic"
	SchemeWebTransport = "https"
)

// ParseStandaloneURL checks a standalone machine URL (see SchemeQUIC/SchemeWebTransport) and
// returns it, with WebTransport's path defaulting to WebTransportPath.
func ParseStandaloneURL(rawURL string) (*url.URL, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid url %q: %w", rawURL, err)
	}
	switch u.Scheme {
	case SchemeYamux, SchemeQUIC, SchemeWebTransport:
	default:
		return nil, fmt.Errorf("unsupported url scheme %q (use yamux://host:port, quic://host:port, or "+
			"https://host:port for WebTransport)", u.Scheme)
	}
	if u.Host == "" || u.Port() == "" {
		return nil, fmt.Errorf("invalid url %q: missing host:port", rawURL)
	}
	if u.Scheme == SchemeWebTransport && (u.Path == "" || u.Path == "/") {
		u.Path = WebTransportPath
	}
	return u, nil
}

// ConnectStandalone connects to the standalone machine at rawURL (see ParseStandaloneURL)
// over yamux, QUIC or WebTransport, and joins realm.
func ConnectStandalone(ctx context.Context, rawURL, certHash, realm string,
	authenticator auth.ClientAuthenticator) (*MachineConn, error) {
	u, err := ParseStandaloneURL(rawURL)
	if err != nil {
		return nil, err
	}
	// yamux has no TLS, so there's no certificate for certHash to pin: refuse one rather
	// than connect unencrypted to a machine that looks pinned.
	if u.Scheme == SchemeYamux && certHash != "" {
		return nil, fmt.Errorf("cert-hash is for quic:// and https:// URLs: yamux has no TLS " +
			"(remove the cert-hash, or use a quic:// URL)")
	}
	client := &xconn.Client{Authenticator: authenticator}
	// Without a certHash, the certificate is checked against the system's trusted CAs.
	if certHash != "" {
		client.CertificateFingerprint, err = common.ParseCertificateFingerprint(certHash)
		if err != nil {
			return nil, err
		}
	}
	session, err := client.Connect(ctx, u.String(), realm)
	if err != nil {
		return nil, err
	}
	return &MachineConn{Session: session}, nil
}

// MachineConn owns a machine session and its connection: closing either closes both.
// Feature streams are attached to ordinary RPC arguments and results.
type MachineConn struct {
	*xconn.Session
}

// Connection is the underlying connection shared by the session and its streams.
func (c *MachineConn) Connection() io.Closer { return c.Session }
