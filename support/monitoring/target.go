package monitoring

import (
	"errors"
	"net/netip"
	"net/url"
	"strings"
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

	if addr, err := netip.ParseAddr(host); err == nil {
		if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsUnspecified() || addr.IsMulticast() {
			return ErrBadTarget
		}
	}

	return nil
}
