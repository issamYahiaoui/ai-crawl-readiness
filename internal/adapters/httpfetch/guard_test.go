package httpfetch

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
)

func TestBlocked(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254", "0.0.0.0",
		"100.64.0.1", "224.0.0.1", "255.255.255.255", "198.18.0.1", "::1", "::", "fe80::1",
		"fc00::1", "fd12:3456::1", "ff02::1", "::ffff:127.0.0.1", "::ffff:10.0.0.1", "64:ff9b::a00:1", "2002:a00:1::",
	}
	public := []string{"93.184.216.34", "1.1.1.1", "8.8.8.8", "2606:4700:4700::1111", "::ffff:1.1.1.1"}
	for _, s := range blocked {
		if !Blocked(netip.MustParseAddr(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	for _, s := range public {
		if Blocked(netip.MustParseAddr(s)) {
			t.Errorf("%s should be allowed", s)
		}
	}
	if !Blocked(netip.Addr{}) {
		t.Error("the zero address should be blocked")
	}
}

func TestGuardControl(t *testing.T) {
	if err := guardControl("tcp", "10.0.0.1:80", nil); !errors.Is(err, ErrBlockedAddress) {
		t.Errorf("private: %v", err)
	}
	if err := guardControl("tcp", "not-an-address", nil); !errors.Is(err, ErrBlockedAddress) {
		t.Errorf("garbage: %v", err)
	}
	if err := guardControl("tcp", "1.1.1.1:443", nil); err != nil {
		t.Errorf("public: %v", err)
	}
}

func TestCheckHost(t *testing.T) {
	ctx := context.Background()
	if err := checkHost(ctx, net.DefaultResolver, "192.168.0.10"); !errors.Is(err, ErrBlockedAddress) {
		t.Errorf("literal private: %v", err)
	}
	if err := checkHost(ctx, net.DefaultResolver, "1.1.1.1"); err != nil {
		t.Errorf("literal public: %v", err)
	}
	// "localhost" resolves from /etc/hosts, so no network is needed.
	if err := checkHost(ctx, net.DefaultResolver, "localhost"); !errors.Is(err, ErrBlockedAddress) {
		t.Errorf("localhost: %v", err)
	}
}
