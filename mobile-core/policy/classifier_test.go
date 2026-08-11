package policy

import (
	"net/netip"
	"testing"
	"time"
)

func TestClassifierCNClient(t *testing.T) {
	classifier := NewClassifier(
		RegionCN,
		[]string{"internal.re8ch.com"},
		[]string{"baidu.com", "bilibili.com"},
		[]netip.Prefix{netip.MustParsePrefix("100.64.0.0/10")},
		[]netip.Prefix{netip.MustParsePrefix("223.0.0.0/8")},
	)
	tests := []struct {
		name string
		dest Destination
		want Outbound
	}{
		{"enterprise domain", Destination{Domain: "api.internal.re8ch.com"}, OutboundNetBird},
		{"enterprise cidr", Destination{IP: netip.MustParseAddr("100.123.1.2")}, OutboundNetBird},
		{"cn suffix", Destination{Domain: "www.bilibili.com"}, OutboundDirect},
		{"cn ip", Destination{IP: netip.MustParseAddr("223.5.5.5")}, OutboundDirect},
		{"global", Destination{Domain: "google.com"}, OutboundSmartEgress},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := classifier.Classify(test.dest).Outbound; got != test.want {
				t.Fatalf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestClassifierGlobalClientUsesCNFabric(t *testing.T) {
	classifier := NewClassifier(RegionGlobal, nil, []string{"baidu.com"}, nil, nil)
	if got := classifier.Classify(Destination{Domain: "baidu.com"}).Outbound; got != OutboundSmartEgress {
		t.Fatalf("got %s, want %s", got, OutboundSmartEgress)
	}
	if got := classifier.Classify(Destination{Domain: "google.com"}).Outbound; got != OutboundDirect {
		t.Fatalf("got %s, want %s", got, OutboundDirect)
	}
}

func TestDNSCacheExpires(t *testing.T) {
	cache := NewDNSCache()
	now := time.Unix(1_700_000_000, 0)
	address := netip.MustParseAddr("203.0.113.10")
	cache.Store("Video.Example.", []netip.Addr{address}, time.Minute, now)
	if domain, ok := cache.Domain(address, now.Add(30*time.Second)); !ok || domain != "video.example" {
		t.Fatalf("unexpected cache result %q %v", domain, ok)
	}
	if _, ok := cache.Domain(address, now.Add(61*time.Second)); ok {
		t.Fatal("expired entry remained available")
	}
}
