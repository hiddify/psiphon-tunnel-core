package psiphon

import (
	"slices"
	"testing"
	"time"

	"github.com/Psiphon-Labs/psiphon-tunnel-core/psiphon/common/protocol"
	"golang.org/x/time/rate"
)

// TestAggressiveEstablishmentInproxy verifies that the candidates of
// aggressive establishment mode, which name their protocol, follow the rules
// selectProtocol applies to in-proxy protocols: the dial rate limit, and no
// in-proxy dials after a broker returned MustUpgrade.
func TestAggressiveEstablishmentInproxy(t *testing.T) {

	inproxyOSSH := protocol.TunnelProtocolPlusInproxyWebRTC(protocol.TUNNEL_PROTOCOL_OBFUSCATED_SSH)

	mixedServerEntry := makeMockServerEntries(protocol.TUNNEL_PROTOCOL_OBFUSCATED_SSH, "", "", "", 1)[0]
	mixedServerEntry.InproxyOSSHPort = 4000
	mixedServerEntry.Capabilities = append(
		mixedServerEntry.Capabilities, protocol.GetCapability(inproxyOSSH))

	inproxyServerEntry := makeMockServerEntries(inproxyOSSH, "", "", "", 1)[0]
	inproxyServerEntry.InproxyOSSHPort = 4000

	config := &Config{}
	config.SetSignalComponentFailure(func() {})
	constraints := &protocolSelectionConstraints{
		config: config,
		limitTunnelProtocols: protocol.TunnelProtocols{
			protocol.TUNNEL_PROTOCOL_OBFUSCATED_SSH, inproxyOSSH},
		inproxyClientDialRateLimiter: rate.NewLimiter(rate.Every(time.Hour), 1),
	}

	protocols := constraints.aggressiveProtocols(mixedServerEntry)
	if !slices.Contains(protocols, inproxyOSSH) ||
		!slices.Contains(protocols, protocol.TUNNEL_PROTOCOL_OBFUSCATED_SSH) {
		t.Fatalf("unexpected protocols: %v", protocols)
	}

	delay, ok := constraints.takePreSelectedProtocol(inproxyOSSH)
	if !ok || delay != 0 {
		t.Fatalf("unexpected first in-proxy candidate: %v %v", delay, ok)
	}
	delay, ok = constraints.takePreSelectedProtocol(inproxyOSSH)
	if !ok || delay < time.Minute {
		t.Fatalf("in-proxy candidate is not rate limited: %v %v", delay, ok)
	}
	delay, ok = constraints.takePreSelectedProtocol(protocol.TUNNEL_PROTOCOL_OBFUSCATED_SSH)
	if !ok || delay != 0 {
		t.Fatalf("unexpected direct candidate: %v %v", delay, ok)
	}

	config.OnInproxyMustUpgrade()

	protocols = constraints.aggressiveProtocols(mixedServerEntry)
	if !slices.Equal(protocols, protocol.TunnelProtocols{protocol.TUNNEL_PROTOCOL_OBFUSCATED_SSH}) {
		t.Fatalf("unexpected protocols after MustUpgrade: %v", protocols)
	}
	protocols = constraints.aggressiveProtocols(inproxyServerEntry)
	if !slices.Equal(protocols, protocol.TunnelProtocols{inproxyOSSH}) {
		t.Fatalf("unexpected in-proxy only protocols after MustUpgrade: %v", protocols)
	}
	_, ok = constraints.takePreSelectedProtocol(inproxyOSSH)
	if ok {
		t.Fatal("in-proxy candidate dialed after MustUpgrade")
	}
}
