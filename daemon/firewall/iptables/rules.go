package iptables

import (
	"strconv"

	"sailsnitch/daemon/core"
	"sailsnitch/daemon/log"
)

const (
	interceptionTable          = "mangle"
	connectionsChain           = "OUTPUT"
	dnsResponsesChain          = "INPUT"
	loopbackInterface          = "lo"
	androidAppSupportUIDRange  = "500000-699999"
	dnsServerPort              = "53"
	nfqueueTarget              = "NFQUEUE"
	queueBypassOption          = "--queue-bypass"
	interceptedConntrackStates = "NEW,RELATED"
)

func (ipt *Iptables) getBypassQueue() string {
	if !ipt.bypassQueue {
		return ""
	}

	return queueBypassOption
}

func (ipt *Iptables) queueTarget() []string {
	return []string{"-j", nfqueueTarget, "--queue-num", strconv.Itoa(int(ipt.QueueNum)), ipt.getBypassQueue()}
}

func (ipt *Iptables) connectionsRule() []string {
	return append([]string{
		connectionsChain,
		"-t", interceptionTable,
		"!", "-o", loopbackInterface,
		"-m", "conntrack", "--ctstate", interceptedConntrackStates,
		"-m", "owner", "!", "--uid-owner", androidAppSupportUIDRange,
	}, ipt.queueTarget()...)
}

// Loopback stays included: apps that resolve through the systemd-resolved
// stub only receive their DNS responses over loopback.
func (ipt *Iptables) dnsResponsesRule() []string {
	return append([]string{
		dnsResponsesChain,
		"-t", interceptionTable,
		"--protocol", "udp",
		"--sport", dnsServerPort,
	}, ipt.queueTarget()...)
}

// RunRule inserts or deletes a firewall rule.
func (ipt *Iptables) RunRule(action Action, enable bool, logError bool, rule []string) (err4, err6 error) {
	if !enable {
		action = DELETE
	}

	// If the last argument of the rule is "", the iptables command fails.
	// So if the user selects "QueueBypass: false", delete the last token of the rule,
	// which will be "".
	args := len(rule)
	if rule[args-1] == "" {
		rule = append(rule[:args-1], rule[args:]...)
	}
	rule = append([]string{string(action)}, rule...)

	ipt.Lock()
	defer ipt.Unlock()

	if _, err4 = core.Exec(ipt.bin, rule); err4 != nil {
		if logError {
			log.Error("Error while running firewall rule, ipv4 err: %s", err4)
			log.Error("rule: %s", rule)
		}
	}

	// On some systems IPv6 is disabled
	if core.IPv6Enabled {
		if _, err6 = core.Exec(ipt.bin6, rule); err6 != nil {
			if logError {
				log.Error("Error while running firewall rule, ipv6 err: %s", err6)
				log.Error("rule: %s", rule)
			}
		}
	}

	return
}

// QueueDNSResponses inserts the rule that sends DNS responses to us at the
// top of mangle INPUT, so that resolved domains can be cached. Accepted
// packets still pass the ConnMan rules in filter INPUT.
func (ipt *Iptables) QueueDNSResponses(enable bool, logError bool) (err4, err6 error) {
	return ipt.RunRule(INSERT, enable, logError, ipt.dnsResponsesRule())
}

// QueueConnections inserts the rule that sends new outbound connections to us
// at the top of mangle OUTPUT. Connections are queued until the user denies
// or accepts them, or a timeout applies the default action. Accepted packets
// still pass the ConnMan rules in filter OUTPUT.
func (ipt *Iptables) QueueConnections(enable bool, logError bool) (error, error) {
	return ipt.RunRule(INSERT, enable, logError, ipt.connectionsRule())
}
