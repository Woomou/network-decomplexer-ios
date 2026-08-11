package dataplane

import "net/netip"

func netipParseAddr(value string) (netip.Addr, error) {
	return netip.ParseAddr(value)
}
