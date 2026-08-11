package dataplane

import (
	"context"
	"fmt"
	"net"

	"github.com/Woomou/network-decomplexer-ios/mobile-core/policy"
)

type Dialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

type Router struct {
	Classifier *policy.Classifier
	Direct     Dialer
	NetBird    Dialer
	Egress     Dialer
}

func (r *Router) DialContext(ctx context.Context, network, address, domain string) (net.Conn, policy.Decision, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, policy.Decision{}, fmt.Errorf("parse destination: %w", err)
	}
	destination := policy.Destination{Domain: domain}
	if ip, parseErr := netipParseAddr(host); parseErr == nil {
		destination.IP = ip
	}
	decision := r.Classifier.Classify(destination)
	dialer := r.Direct
	switch decision.Outbound {
	case policy.OutboundNetBird:
		dialer = r.NetBird
	case policy.OutboundSmartEgress:
		dialer = r.Egress
	}
	if dialer == nil {
		return nil, decision, fmt.Errorf("outbound %s is unavailable", decision.Outbound)
	}
	connection, err := dialer.DialContext(ctx, network, address)
	return connection, decision, err
}
