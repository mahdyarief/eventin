package webhooks

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"syscall"
)

// ErrBlockedURL means a webhook URL is malformed or points at a host the
// server must never call (loopback, private, link-local/metadata).
var ErrBlockedURL = errors.New("webhooks: url not allowed")

// cgnat is the shared address space (RFC 6598) that netip does not flag as private.
var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// blockedIP reports whether ip is not a public unicast address.
func blockedIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	return !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() || cgnat.Contains(ip)
}

// ValidateURL checks a webhook URL at create/update time: http(s), a host,
// no credentials, and every resolved address public. Dial-time checks in
// safeDialControl still guard against DNS answers changing later.
func ValidateURL(ctx context.Context, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
		return ErrBlockedURL
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", u.Hostname())
	if err != nil || len(ips) == 0 {
		return fmt.Errorf("%w: host does not resolve", ErrBlockedURL)
	}
	for _, ip := range ips {
		if blockedIP(ip) {
			return ErrBlockedURL
		}
	}
	return nil
}

// safeDialControl refuses a connection to a blocked address, after DNS
// resolution, so a rebinding host cannot reach internal services.
func safeDialControl(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil || blockedIP(ap.Addr()) {
		return ErrBlockedURL
	}
	return nil
}
