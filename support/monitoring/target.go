package monitoring

import (
	"errors"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
)

var ErrBadTarget = errors.New("Only public http(s) addresses can be monitored.")

// ValidateTarget rejects URLs that would make the server call itself or its network.
func ValidateTarget(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return ErrBadTarget
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return ErrBadTarget
	}

	if addr, err := netip.ParseAddr(host); err == nil && isInternal(addr) {
		return ErrBadTarget
	}

	return nil
}

func isInternal(addr netip.Addr) bool {
	addr = addr.Unmap()

	return addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() ||
		addr.IsUnspecified() || addr.IsMulticast() || addr.IsInterfaceLocalMulticast() ||
		// 100.64.0.0/10 carrier-grade NAT, used for pod networks in some clusters
		netip.MustParsePrefix("100.64.0.0/10").Contains(addr)
}

// refuseInternal runs right before each connection, after DNS, so redirects and
// DNS answers cannot lead the probe into the server's own network.
func refuseInternal(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return ErrBadTarget
	}

	if isInternal(addrPort.Addr()) {
		return ErrBadTarget
	}

	return nil
}
