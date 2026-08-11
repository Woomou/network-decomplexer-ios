package mihomo

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"

	M "github.com/metacubex/mihomo/adapter/outbound"
	C "github.com/metacubex/mihomo/constant"
)

type Endpoint struct {
	Name       string
	Server     string
	Port       int
	ServerName string
	Credential string
}

type Dialer struct {
	adapter C.ProxyAdapter
}

func NewHysteria2(endpoint Endpoint) (*Dialer, error) {
	adapter, err := M.NewHysteria2(M.Hysteria2Option{
		Name:     endpoint.Name,
		Server:   endpoint.Server,
		Port:     endpoint.Port,
		Password: endpoint.Credential,
		SNI:      endpoint.ServerName,
		ALPN:     []string{"h3"},
		UdpMTU:   1197,
	})
	if err != nil {
		return nil, fmt.Errorf("create Hysteria2 outbound: %w", err)
	}
	return &Dialer{adapter: adapter}, nil
}

func NewTrojanTLS(endpoint Endpoint) (*Dialer, error) {
	adapter, err := M.NewTrojan(M.TrojanOption{
		Name:     endpoint.Name,
		Server:   endpoint.Server,
		Port:     endpoint.Port,
		Password: endpoint.Credential,
		SNI:      endpoint.ServerName,
		ALPN:     []string{"http/1.1"},
		UDP:      true,
	})
	if err != nil {
		return nil, fmt.Errorf("create Trojan TLS outbound: %w", err)
	}
	return &Dialer{adapter: adapter}, nil
}

func (d *Dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	metadata, err := metadata(network, address)
	if err != nil {
		return nil, err
	}
	connection, err := d.adapter.DialContext(ctx, metadata)
	if err != nil {
		return nil, err
	}
	return connection, nil
}

func (d *Dialer) Close() error {
	return d.adapter.Close()
}

func metadata(network, address string) (*C.Metadata, error) {
	host, rawPort, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("parse destination: %w", err)
	}
	port, err := strconv.ParseUint(rawPort, 10, 16)
	if err != nil || port == 0 {
		return nil, fmt.Errorf("invalid destination port %q", rawPort)
	}
	networkType := C.TCP
	if strings.HasPrefix(strings.ToLower(network), "udp") {
		networkType = C.UDP
	} else if !strings.HasPrefix(strings.ToLower(network), "tcp") {
		return nil, fmt.Errorf("unsupported network %q", network)
	}
	result := &C.Metadata{NetWork: networkType, Type: C.INNER, DstPort: uint16(port)}
	if address, parseErr := netip.ParseAddr(host); parseErr == nil {
		result.DstIP = address
	} else {
		result.Host = host
	}
	return result, nil
}
