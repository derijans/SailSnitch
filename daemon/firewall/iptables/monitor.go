package iptables

import (
	"strconv"
	"strings"

	"sailsnitch/daemon/core"
	"sailsnitch/daemon/firewall/common"
	"sailsnitch/daemon/log"
)

// AreRulesLoaded checks that each interception rule is still the first rule
// of its chain, and that the system rules are loaded.
func (ipt *Iptables) AreRulesLoaded() bool {
	if !ipt.interceptionRulesFirst(ipt.bin) {
		return false
	}
	if core.IPv6Enabled && !ipt.interceptionRulesFirst(ipt.bin6) {
		return false
	}
	return ipt.systemRulesLoaded()
}

func (ipt *Iptables) interceptionRulesFirst(binary string) bool {
	return ipt.queueRuleFirst(binary, connectionsChain) && ipt.queueRuleFirst(binary, dnsResponsesChain)
}

func (ipt *Iptables) queueRuleFirst(binary, chain string) bool {
	listing, err := core.Exec(binary, []string{"-t", interceptionTable, "-S", chain})
	if err != nil {
		return false
	}
	return sendsToQueue(firstRuleOf(listing, chain), ipt.QueueNum)
}

func firstRuleOf(chainListing, chain string) string {
	rulePrefix := "-A " + chain + " "
	for _, line := range strings.Split(chainListing, "\n") {
		if strings.HasPrefix(line, rulePrefix) {
			return line
		}
	}
	return ""
}

func sendsToQueue(rule string, queueNum uint16) bool {
	target := "-j " + nfqueueTarget + " --queue-num " + strconv.Itoa(int(queueNum))
	return strings.Contains(rule+" ", target+" ")
}

func (ipt *Iptables) systemRulesLoaded() bool {
	ipt.chains.RLock()
	defer ipt.chains.RUnlock()
	for _, rule := range ipt.chains.Rules {
		if !ipt.systemRuleListed(ipt.bin, rule) {
			return false
		}
		if core.IPv6Enabled && !ipt.systemRuleListed(ipt.bin6, rule) {
			return false
		}
	}
	return true
}

func (ipt *Iptables) systemRuleListed(binary string, rule *SystemRule) bool {
	listing, err := core.Exec(binary, []string{"-n", "-L", rule.Chain, "-t", rule.Table})
	if err != nil {
		return true
	}
	return ipt.regexSystemRulesQuery.FindString(listing) != ""
}

// reloadRulesCallback gets called when the interception rules are not present or after the configuration file changes.
func (ipt *Iptables) reloadRulesCallback() {
	log.Important("firewall rules changed, reloading")
	ipt.CleanRules(false)
	ipt.AddSystemRules(common.ReloadRules, common.BackupChains)
	if ipt.intercepting.Load() {
		ipt.addInterceptionRules()
	}
}

// preloadConfCallback gets called before the fw configuration is reloaded
func (ipt *Iptables) preloadConfCallback() {
	log.Info("iptables config changed, reloading")
	ipt.DeleteSystemRules(common.ForcedDelRules, common.BackupChains, log.GetLogLevel() == log.DEBUG)
}
