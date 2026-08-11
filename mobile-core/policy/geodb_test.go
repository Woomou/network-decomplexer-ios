package policy

import (
	"bytes"
	"compress/gzip"
	"testing"
)

func gzipData(t *testing.T, value string) []byte {
	t.Helper()
	var target bytes.Buffer
	compressed := gzip.NewWriter(&target)
	if _, err := compressed.Write([]byte(value)); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	return target.Bytes()
}

func TestLoadGeoDBAndBuildClassifier(t *testing.T) {
	raw := gzipData(t, `{"schema_version":"re8ch.geodb/v1","version":"test","cn_domains":["baidu.com"],"cn_cidrs":["223.0.0.0/8"]}`)
	database, err := LoadGeoDBGzip(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	classifier, err := database.Classifier(RegionCN, []string{"corp.example"}, []string{"100.64.0.0/10"})
	if err != nil {
		t.Fatal(err)
	}
	if decision := classifier.Classify(Destination{Domain: "www.baidu.com"}); decision.Outbound != OutboundDirect {
		t.Fatalf("unexpected decision: %#v", decision)
	}
}

func TestRejectsUnknownGeoDBSchema(t *testing.T) {
	raw := gzipData(t, `{"schema_version":"future/v2"}`)
	if _, err := LoadGeoDBGzip(bytes.NewReader(raw)); err == nil {
		t.Fatal("expected schema error")
	}
}
