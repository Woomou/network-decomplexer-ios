package policy

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
)

type GeoDB struct {
	SchemaVersion string   `json:"schema_version"`
	Version       string   `json:"version"`
	CNDomains     []string `json:"cn_domains"`
	CNCIDRs       []string `json:"cn_cidrs"`
}

func LoadGeoDBGzip(source io.Reader) (*GeoDB, error) {
	compressed, err := gzip.NewReader(source)
	if err != nil {
		return nil, fmt.Errorf("open geodb gzip: %w", err)
	}
	defer compressed.Close()
	decoder := json.NewDecoder(compressed)
	var database GeoDB
	if err := decoder.Decode(&database); err != nil {
		return nil, fmt.Errorf("decode geodb: %w", err)
	}
	if database.SchemaVersion != "re8ch.geodb/v1" {
		return nil, fmt.Errorf("unsupported geodb schema %q", database.SchemaVersion)
	}
	return &database, nil
}

func (g *GeoDB) Classifier(region Region, enterpriseDomains, enterpriseCIDRs []string) (*Classifier, error) {
	parse := func(values []string) ([]netip.Prefix, error) {
		prefixes := make([]netip.Prefix, 0, len(values))
		for _, value := range values {
			prefix, err := netip.ParsePrefix(value)
			if err != nil {
				return nil, fmt.Errorf("parse CIDR %q: %w", value, err)
			}
			prefixes = append(prefixes, prefix.Masked())
		}
		return prefixes, nil
	}
	privatePrefixes, err := parse(enterpriseCIDRs)
	if err != nil {
		return nil, err
	}
	cnPrefixes, err := parse(g.CNCIDRs)
	if err != nil {
		return nil, err
	}
	return NewClassifier(region, enterpriseDomains, g.CNDomains, privatePrefixes, cnPrefixes), nil
}
