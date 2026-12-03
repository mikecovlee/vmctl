package config

import (
	"fmt"
	"net/netip"
)

func validateGuestForwards(rules []GuestForward) error {
	seen := make(map[netip.AddrPort]bool)
	for _, rule := range rules {
		address, err := netip.ParseAddr(rule.Address)
		if err != nil || !address.Is4() {
			return fmt.Errorf("%w: network.guestForwards.address", ErrInvalid)
		}
		ip := address.As4()
		if ip[0] != 10 || ip[1] != 0 || ip[2] != 2 || ip[3] < 4 || ip[3] == 15 || ip[3] == 255 {
			return fmt.Errorf("%w: guest forwarding address must be an unused 10.0.2.4-254 address, excluding guest 10.0.2.15", ErrInvalid)
		}
		target, err := netip.ParseAddr(rule.Target)
		if err != nil || !target.Is4() || target.IsUnspecified() || target.IsMulticast() || target == netip.AddrFrom4([4]byte{255, 255, 255, 255}) || rule.Port < 1 || rule.Port > 65535 || rule.TargetPort < 1 || rule.TargetPort > 65535 {
			return fmt.Errorf("%w: network.guestForwards target/port", ErrInvalid)
		}
		endpoint := netip.AddrPortFrom(address, uint16(rule.Port))
		if seen[endpoint] {
			return fmt.Errorf("%w: duplicate guest forwarding endpoint", ErrInvalid)
		}
		seen[endpoint] = true
	}
	return nil
}
