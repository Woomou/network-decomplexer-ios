package policy

import (
	"net/netip"
	"sync"
	"time"
)

type DNSCache struct {
	mu      sync.RWMutex
	entries map[netip.Addr]dnsEntry
}

type dnsEntry struct {
	domain    string
	expiresAt time.Time
}

func NewDNSCache() *DNSCache {
	return &DNSCache{entries: make(map[netip.Addr]dnsEntry)}
}

func (c *DNSCache) Store(domain string, addresses []netip.Addr, ttl time.Duration, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, address := range addresses {
		if address.IsValid() {
			c.entries[address] = dnsEntry{domain: normalizeDomain(domain), expiresAt: now.Add(ttl)}
		}
	}
}

func (c *DNSCache) Domain(address netip.Addr, now time.Time) (string, bool) {
	c.mu.RLock()
	entry, ok := c.entries[address]
	c.mu.RUnlock()
	if !ok || !entry.expiresAt.After(now) {
		if ok {
			c.mu.Lock()
			delete(c.entries, address)
			c.mu.Unlock()
		}
		return "", false
	}
	return entry.domain, true
}
