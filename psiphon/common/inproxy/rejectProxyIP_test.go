package inproxy

import (
	"net"
	"testing"

	"github.com/Psiphon-Labs/psiphon-tunnel-core/psiphon/internal/testutils"
)

func TestCheckRemoteProxyIP(t *testing.T) {

	rejectedIP := net.ParseIP("192.0.2.1")
	acceptedIP := net.ParseIP("192.0.2.2")

	var connected []net.IP
	config := &ClientConfig{
		Logger:           testutils.NewTestLogger(),
		RejectProxyIP:    func(proxyIP net.IP) bool { return proxyIP.Equal(rejectedIP) },
		OnProxyConnected: func(proxyIP net.IP) { connected = append(connected, proxyIP) },
	}

	if checkRemoteProxyIP(config, rejectedIP) == nil {
		t.Fatal("rejected proxy accepted")
	}
	if checkRemoteProxyIP(config, nil) != nil {
		t.Fatal("proxy with an unknown IP rejected")
	}
	if len(connected) != 0 {
		t.Fatalf("unexpected connected callbacks: %v", connected)
	}
	if checkRemoteProxyIP(config, acceptedIP) != nil {
		t.Fatal("accepted proxy rejected")
	}
	if len(connected) != 1 || !connected[0].Equal(acceptedIP) {
		t.Fatalf("unexpected connected callbacks: %v", connected)
	}

	config.RejectProxyIP = nil
	config.OnProxyConnected = nil
	if checkRemoteProxyIP(config, rejectedIP) != nil {
		t.Fatal("proxy rejected without a filter")
	}
}
