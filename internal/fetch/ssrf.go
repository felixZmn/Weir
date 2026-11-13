package fetch

import (
	"fmt"
	"net"
	"net/netip"
	"strings"
)

// Blocked reports whether addr is private/loopback/link-local/metadata unless allow-listed.
func Blocked(host string, ip net.IP, allowCIDRs []string, allowHosts []string) error {
	h := strings.ToLower(strings.TrimSpace(host))
	for _, a := range allowHosts {
		if strings.EqualFold(strings.TrimSpace(a), h) {
			return nil
		}
	}
	if ip == nil {
		return fmt.Errorf("nil ip")
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return fmt.Errorf("invalid ip")
	}
	addr = addr.Unmap()
	for _, c := range allowCIDRs {
		pfx, err := netip.ParsePrefix(strings.TrimSpace(c))
		if err != nil {
			continue
		}
		if pfx.Contains(addr) {
			return nil
		}
	}
	if isBlockedAddr(addr) {
		return fmt.Errorf("blocked target address %s", addr)
	}
	return nil
}

func isBlockedAddr(addr netip.Addr) bool {
	if !addr.IsValid() {
		return true
	}
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsUnspecified() {
		return true
	}
	// Cloud metadata commonly 169.254.169.254 (link-local already) and IPv6 equivalents
	if addr.Is4() {
		a := addr.As4()
		// 169.254.0.0/16 covered by link-local; also block 100.64.0.0/10? skip CGNAT for now
		_ = a
	}
	return false
}

// ResolveAndCheck resolves host and ensures at least one address is allowed; all must pass.
func ResolveAndCheck(host string, allowCIDRs, allowHosts []string) error {
	// strip port
	h := host
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		if hh, _, err := net.SplitHostPort(host); err == nil {
			h = hh
		}
	}
	h = strings.Trim(h, "[]")
	for _, a := range allowHosts {
		if strings.EqualFold(strings.TrimSpace(a), strings.ToLower(h)) {
			return nil
		}
	}
	ips, err := net.LookupIP(h)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", h, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("no addresses for %s", h)
	}
	for _, ip := range ips {
		if err := Blocked(h, ip, allowCIDRs, allowHosts); err != nil {
			return err
		}
	}
	return nil
}
