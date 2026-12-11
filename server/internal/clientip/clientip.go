// Package clientip resolves the address of the client behind a request.
//
// Without trusted proxies the client is the TCP peer. When the peer is a
// trusted reverse proxy:
//
//   - If X-Forwarded-For is present, the client is its right-most entry that
//     is not itself a trusted proxy. If every entry is a trusted proxy, the
//     right-most entry (the one the peer itself appended) is used. If the
//     header is unusable (too long, or an entry that can't be parsed before an
//     untrusted one is found), the peer is used. X-Real-IP is then ignored:
//     a client can set it, and some proxies pass it through unchanged.
//   - Only if X-Forwarded-For is absent is X-Real-IP used, then the peer.
//
// Headers from any other peer are ignored, so a direct client can't spoof its
// address.
package clientip

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"
)

// maxHeaderLength bounds the forwarding headers that are parsed; a longer
// header is treated as unusable rather than split and scanned.
const maxHeaderLength = 4096

// Resolver resolves client addresses for one set of trusted proxies.
type Resolver struct {
	trusted []netip.Prefix
}

// NewResolver builds a resolver from TRUSTED_PROXIES entries: IP addresses
// and CIDR ranges. Any malformed entry is an error naming that entry.
func NewResolver(proxies []string) (*Resolver, error) {
	trusted := make([]netip.Prefix, 0, len(proxies))
	for _, entry := range proxies {
		prefix, err := parseProxy(strings.TrimSpace(entry))
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: invalid entry %q: want an IP address or CIDR range such as 127.0.0.1 or 172.17.0.0/16", entry)
		}
		trusted = append(trusted, prefix)
	}
	return &Resolver{trusted: trusted}, nil
}

func parseProxy(entry string) (netip.Prefix, error) {
	if strings.Contains(entry, "/") {
		prefix, err := netip.ParsePrefix(entry)
		if err != nil {
			return netip.Prefix{}, err
		}
		if prefix.Addr().Is4In6() {
			bits := prefix.Bits() - 96
			if bits < 0 {
				return netip.Prefix{}, fmt.Errorf("mapped prefix too wide")
			}
			prefix = netip.PrefixFrom(prefix.Addr().Unmap(), bits)
		}
		return prefix.Masked(), nil
	}
	addr, err := netip.ParseAddr(entry)
	if err != nil {
		return netip.Prefix{}, err
	}
	addr = normalize(addr)
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

func normalize(addr netip.Addr) netip.Addr {
	return addr.Unmap().WithZone("")
}

func (r *Resolver) isTrusted(addr netip.Addr) bool {
	for _, prefix := range r.trusted {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// ClientIP returns the resolved client address. An unparsable peer address
// is returned as it is (without port), and is never trusted.
func (r *Resolver) ClientIP(request *http.Request) string {
	peerText := peerHost(request.RemoteAddr)
	peer, err := netip.ParseAddr(peerText)
	if err != nil {
		return peerText
	}
	peer = normalize(peer)
	if !r.isTrusted(peer) {
		return peer.String()
	}
	if forwarded := request.Header.Values("X-Forwarded-For"); len(forwarded) > 0 {
		if addr, ok := r.fromForwardedFor(forwarded); ok {
			return addr.String()
		}
		return peer.String()
	}
	if addr, ok := parseEntry(request.Header.Get("X-Real-IP")); ok {
		return addr.String()
	}
	return peer.String()
}

// fromForwardedFor walks the entries from the right, skipping trusted
// proxies. A malformed entry stops the walk: entries left of it can't be
// attributed to a trusted proxy. If every entry is trusted, the right-most
// one is returned: it was appended by the peer, so the client can't choose
// it, whereas a client can prepend any entries it likes.
func (r *Resolver) fromForwardedFor(values []string) (netip.Addr, bool) {
	joined := strings.Join(values, ",")
	if len(joined) > maxHeaderLength {
		return netip.Addr{}, false
	}
	entries := strings.Split(joined, ",")
	var nearest netip.Addr
	for i := len(entries) - 1; i >= 0; i-- {
		addr, ok := parseEntry(entries[i])
		if !ok {
			return netip.Addr{}, false
		}
		if !r.isTrusted(addr) {
			return addr, true
		}
		if !nearest.IsValid() {
			nearest = addr
		}
	}
	return nearest, nearest.IsValid()
}

func parseEntry(entry string) (netip.Addr, bool) {
	entry = strings.TrimSpace(entry)
	if entry == "" || len(entry) > maxHeaderLength {
		return netip.Addr{}, false
	}
	if addr, err := netip.ParseAddr(entry); err == nil {
		return normalize(addr), true
	}
	if addrPort, err := netip.ParseAddrPort(entry); err == nil {
		return normalize(addrPort.Addr()), true
	}
	return netip.Addr{}, false
}

func peerHost(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return host
}

var current atomic.Pointer[Resolver]

func init() {
	current.Store(&Resolver{})
}

// Configure sets the trusted proxies used by ClientIP. It is called once at
// startup, after the config has been loaded and validated.
func Configure(proxies []string) error {
	resolver, err := NewResolver(proxies)
	if err != nil {
		return err
	}
	current.Store(resolver)
	return nil
}

// ClientIP resolves the client address of a request with the configured
// trusted proxies. Every use of the client IP goes through here.
func ClientIP(request *http.Request) string {
	return current.Load().ClientIP(request)
}
