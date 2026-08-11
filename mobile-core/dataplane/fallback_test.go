package dataplane

import (
	"context"
	"errors"
	"net"
	"reflect"
	"testing"
)

type fakeDialer struct {
	id      string
	order   *[]string
	failure error
}

func (f fakeDialer) DialContext(context.Context, string, string) (net.Conn, error) {
	*f.order = append(*f.order, f.id)
	if f.failure != nil {
		return nil, f.failure
	}
	client, server := net.Pipe()
	_ = server.Close()
	return client, nil
}

func TestFallbackOrderIsHysteriaTLSRelayDirect(t *testing.T) {
	var order []string
	dialer := NewFallbackDialer([]Candidate{
		{ID: "direct", Priority: 40, Dialer: fakeDialer{id: "direct", order: &order}},
		{ID: "relay", Priority: 30, Dialer: fakeDialer{id: "relay", order: &order, failure: errors.New("down")}},
		{ID: "hy2", Priority: 10, Dialer: fakeDialer{id: "hy2", order: &order, failure: errors.New("udp blocked")}},
		{ID: "tls", Priority: 20, Dialer: fakeDialer{id: "tls", order: &order, failure: errors.New("tcp blocked")}},
	}, nil)
	connection, err := dialer.DialContext(context.Background(), "tcp", "example.com:443")
	if err != nil {
		t.Fatal(err)
	}
	_ = connection.Close()
	if want := []string{"hy2", "tls", "relay", "direct"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("got %v, want %v", order, want)
	}
}

func TestFallbackReturnsJoinedFailures(t *testing.T) {
	var order []string
	dialer := NewFallbackDialer([]Candidate{
		{ID: "hy2", Priority: 10, Dialer: fakeDialer{id: "hy2", order: &order, failure: errors.New("down")}},
		{ID: "tls", Priority: 20, Dialer: fakeDialer{id: "tls", order: &order, failure: errors.New("down")}},
	}, nil)
	if _, err := dialer.DialContext(context.Background(), "tcp", "example.com:443"); err == nil {
		t.Fatal("expected all-path failure")
	}
}
