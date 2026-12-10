package webhook

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
)

var (
	blockedNets = mustParseCIDRs(
		"100.64.0.0/10",
		"192.0.0.0/24",
		"198.18.0.0/15",
		"64:ff9b::/96",
	)
)

func mustParseCIDRs(cidrs ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}

// ValidateURL comprueba la dirección al guardar el destino.
func ValidateURL(raw string, allowInsecure bool) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("la dirección es obligatoria")
	}
	if len(raw) > 500 {
		return fmt.Errorf("la dirección no puede superar 500 caracteres")
	}
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() || u.Host == "" {
		return fmt.Errorf("la dirección debe ser una URL absoluta con host")
	}
	if u.User != nil {
		return fmt.Errorf("la dirección no puede incluir usuario ni contraseña")
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return nil
	case "http":
		if allowInsecure {
			return nil
		}
		return fmt.Errorf("la dirección debe usar https")
	default:
		return fmt.Errorf("la dirección debe usar https")
	}
}

// DialControl rechaza IPs locales, privadas o reservadas cuando allowPrivate es falso.
func DialControl(allowPrivate bool) func(network, address string, c syscall.RawConn) error {
	return func(network, address string, _ syscall.RawConn) error {
		if allowPrivate {
			return nil
		}
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			host = address
		}
		ip := net.ParseIP(host)
		if ip == nil {
			return fmt.Errorf("destino no permitido")
		}
		if !IPAllowed(ip) {
			return fmt.Errorf("destino no permitido")
		}
		return nil
	}
}

// IPAllowed indica si la IP puede usarse como destino de webhook.
func IPAllowed(ip net.IP) bool {
	if ip == nil {
		return false
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	addr = addr.Unmap()
	ip = net.IP(addr.AsSlice())
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, n := range blockedNets {
		if n.Contains(ip) {
			return false
		}
	}
	return true
}
