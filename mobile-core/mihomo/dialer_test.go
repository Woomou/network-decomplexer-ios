package mihomo

import (
	"testing"

	C "github.com/metacubex/mihomo/constant"
)

func TestMetadataPreservesDomainForLocalPolicy(t *testing.T) {
	value, err := metadata("tcp", "video.example:443")
	if err != nil {
		t.Fatal(err)
	}
	if value.Host != "video.example" || value.DstPort != 443 || value.NetWork != C.TCP {
		t.Fatalf("unexpected metadata: %#v", value)
	}
}

func TestMetadataUsesDestinationIP(t *testing.T) {
	value, err := metadata("udp", "[2001:db8::1]:443")
	if err != nil {
		t.Fatal(err)
	}
	if !value.DstIP.Is6() || value.Host != "" || value.NetWork != C.UDP {
		t.Fatalf("unexpected metadata: %#v", value)
	}
}

func TestConstructsPinnedOutboundsWithoutNetworkAccess(t *testing.T) {
	hysteria, err := NewHysteria2(Endpoint{Name: "la-hy2", Server: "127.0.0.1", Port: 38443, ServerName: "la.example", Credential: "test"})
	if err != nil {
		t.Fatal(err)
	}
	defer hysteria.Close()
	trojan, err := NewTrojanTLS(Endpoint{Name: "la-trojan", Server: "127.0.0.1", Port: 38443, ServerName: "la.example", Credential: "test"})
	if err != nil {
		t.Fatal(err)
	}
	defer trojan.Close()
}
