package psiphon

import (
	"time"

	"github.com/Psiphon-Labs/psiphon-tunnel-core/psiphon/common/protocol"
)

// aggressiveProtocols returns the tunnel protocols that aggressive
// establishment mode tries for a server entry, one candidate for each. After
// a broker returned MustUpgrade, in-proxy protocols are left out, as in
// selectProtocol, unless they are the only ones; selectProtocol then decides.
func (p *protocolSelectionConstraints) aggressiveProtocols(
	serverEntry *protocol.ServerEntry) protocol.TunnelProtocols {

	protocols := p.supportedProtocols(0, false, serverEntry)

	if p.config.isInproxyMustUpgrade() {
		pruned := protocols.PruneInproxyTunnelProtocols()
		if len(pruned) > 0 {
			return pruned
		}
	}
	return protocols
}

// takePreSelectedProtocol checks the pre-selected protocol of an aggressive
// establishment candidate, and returns the delay to apply before its dial. ok
// is false when the protocol must not be dialed and the caller must select
// another one with selectProtocol.
//
// An in-proxy dial makes one broker offer and fails when there is no match,
// so the rate limit of selectProtocol must also apply here, or the workers
// would send offers as fast as the broker answers them.
//
// Must be called while holding Controller.concurrentEstablishTunnelsMutex.
func (p *protocolSelectionConstraints) takePreSelectedProtocol(
	tunnelProtocol string) (time.Duration, bool) {

	if !protocol.TunnelProtocolUsesInproxy(tunnelProtocol) {
		return 0, true
	}
	if p.config.isInproxyMustUpgrade() {
		return 0, false
	}
	if p.inproxyClientDialRateLimiter == nil {
		return 0, true
	}
	r := p.inproxyClientDialRateLimiter.Reserve()
	if !r.OK() {
		return 0, false
	}
	return r.Delay(), true
}
