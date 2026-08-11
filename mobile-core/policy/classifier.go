package policy

import (
	"net/netip"
	"strings"
)

type Region string

const (
	RegionCN     Region = "CN"
	RegionGlobal Region = "GLOBAL"
)

type Outbound string

const (
	OutboundDirect      Outbound = "DIRECT"
	OutboundNetBird     Outbound = "NETBIRD"
	OutboundSmartEgress Outbound = "SMART_EGRESS"
)

type Destination struct {
	Domain string
	IP     netip.Addr
}

type Decision struct {
	Outbound Outbound
	Class    Region
	Reason   string
}

type Classifier struct {
	clientRegion      Region
	enterpriseDomains *suffixSet
	cnDomains         *suffixSet
	enterpriseCIDRs   []netip.Prefix
	cnCIDRs           []netip.Prefix
}

func NewClassifier(clientRegion Region, enterpriseDomains, cnDomains []string, enterpriseCIDRs, cnCIDRs []netip.Prefix) *Classifier {
	return &Classifier{
		clientRegion:      clientRegion,
		enterpriseDomains: newSuffixSet(enterpriseDomains),
		cnDomains:         newSuffixSet(cnDomains),
		enterpriseCIDRs:   append([]netip.Prefix(nil), enterpriseCIDRs...),
		cnCIDRs:           append([]netip.Prefix(nil), cnCIDRs...),
	}
}

func (c *Classifier) Classify(destination Destination) Decision {
	domain := normalizeDomain(destination.Domain)
	if domain != "" && c.enterpriseDomains.contains(domain) {
		return Decision{Outbound: OutboundNetBird, Reason: "enterprise-domain"}
	}
	if destination.IP.IsValid() && contains(c.enterpriseCIDRs, destination.IP) {
		return Decision{Outbound: OutboundNetBird, Reason: "enterprise-cidr"}
	}

	destinationRegion := RegionGlobal
	reason := "global-default"
	if domain != "" && c.cnDomains.contains(domain) {
		destinationRegion, reason = RegionCN, "geosite-cn"
	} else if destination.IP.IsValid() && contains(c.cnCIDRs, destination.IP) {
		destinationRegion, reason = RegionCN, "geoip-cn"
	}
	if destinationRegion == c.clientRegion {
		return Decision{Outbound: OutboundDirect, Class: destinationRegion, Reason: reason}
	}
	return Decision{Outbound: OutboundSmartEgress, Class: destinationRegion, Reason: reason}
}

func contains(prefixes []netip.Prefix, address netip.Addr) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}

type suffixSet struct {
	root suffixNode
}

type suffixNode struct {
	terminal bool
	children map[string]*suffixNode
}

func newSuffixSet(domains []string) *suffixSet {
	set := &suffixSet{root: suffixNode{children: make(map[string]*suffixNode)}}
	for _, domain := range domains {
		node := &set.root
		labels := strings.Split(normalizeDomain(domain), ".")
		for index := len(labels) - 1; index >= 0; index-- {
			label := labels[index]
			if label == "" {
				continue
			}
			child := node.children[label]
			if child == nil {
				child = &suffixNode{children: make(map[string]*suffixNode)}
				node.children[label] = child
			}
			node = child
		}
		node.terminal = true
	}
	return set
}

func (s *suffixSet) contains(domain string) bool {
	node := &s.root
	labels := strings.Split(normalizeDomain(domain), ".")
	for index := len(labels) - 1; index >= 0; index-- {
		node = node.children[labels[index]]
		if node == nil {
			return false
		}
		if node.terminal {
			return true
		}
	}
	return node.terminal
}

func normalizeDomain(domain string) string {
	return strings.TrimPrefix(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), "."), "+.")
}
