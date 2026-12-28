// Package fetch provides an HTTP client for other people's sites.
package fetch

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"syscall"
	"time"
)

// NewClient's client refuses private addresses, so nobody can use the app to
// reach its own network.
func NewClient() *http.Client {
	return newClient(refusePrivate)
}

func newClient(checkAddress func(network, address string, c syscall.RawConn) error) *http.Client {
	// Why: Control sees the address each connection really goes to, so a redirect
	// or a host name can't lead somewhere private. With a Proxy it would see only
	// the proxy.
	dialer := &net.Dialer{Control: checkAddress}
	return &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DialContext:       dialer.DialContext,
			ForceAttemptHTTP2: true,
			DisableKeepAlives: true,
		},
	}
}

func refusePrivate(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	addr := ap.Addr().Unmap().WithZone("")
	if !addr.IsGlobalUnicast() || addr.IsPrivate() ||
		slices.ContainsFunc(rangesNetipMisses, func(p netip.Prefix) bool { return p.Contains(addr) }) {
		return fmt.Errorf("not a public address: %s", address)
	}
	return nil
}

// Why: 64:ff9b, 2001::/32 and 2002::/16 addresses can wrap a private IPv4 one.
var rangesNetipMisses = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("fec0::/10"),
}
