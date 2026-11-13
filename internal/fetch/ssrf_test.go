package fetch

import (
	"net"
	"testing"
)

func TestBlockedLoopback(t *testing.T) {
	err := Blocked("localhost", net.ParseIP("127.0.0.1"), nil, nil)
	if err == nil {
		t.Fatal("expected block")
	}
}

func TestAllowListHost(t *testing.T) {
	err := Blocked("localhost", net.ParseIP("127.0.0.1"), nil, []string{"localhost"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAllowListCIDR(t *testing.T) {
	err := Blocked("internal", net.ParseIP("10.0.0.5"), []string{"10.0.0.0/8"}, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPublicOK(t *testing.T) {
	err := Blocked("example.com", net.ParseIP("93.184.216.34"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
}
