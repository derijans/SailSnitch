// SPDX-License-Identifier: GPL-3.0-or-later

package uiserver

import (
	"context"
	"encoding/json"
	"testing"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/daemonsettings"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/recent"
	"sailsnitch/agent/internal/rules"
)

type unansweredAsker struct {
	err error
}

func (a unansweredAsker) Ask(_ context.Context, connection *protocol.Connection) (prompt.Answer, prompt.Question, error) {
	return prompt.Answer{}, prompt.Question{Connection: connection}, a.err
}

type fixedDefaults prompt.Defaults

func (d fixedDefaults) PromptDefaults() prompt.Defaults {
	return prompt.Defaults(d)
}

func curlConnection() *protocol.Connection {
	return &protocol.Connection{AppIdentity: "exe:/usr/bin/curl", Protocol: "tcp", DstHost: "example.org", DstIp: "192.0.2.7", DstPort: 443, UserId: 100000}
}

func serverWithDefaults(asker Asker, defaults prompt.Defaults) (*Server, *rules.Store) {
	link := daemonlink.New(streamWaitLimit, func() {})
	store := rules.NewStore(link, func() {})
	return New(Parts{
		Asker:          asker,
		Defaults:       fixedDefaults(defaults),
		Rules:          store,
		Events:         recent.NewEvents(testEventCapacity),
		Daemon:         link,
		DaemonSettings: daemonsettings.NewMirror(link, func() {}),
	}), store
}

func TestUnansweredQuestionsGetThePromptDefaults(t *testing.T) {
	defaults := prompt.Defaults{Action: prompt.Allow, Duration: prompt.UntilRestart, Target: prompt.TargetHost, AlsoMatch: []prompt.Field{prompt.FieldPort}}
	for name, err := range map[string]error{"timeout": prompt.ErrUnanswered, "quiet period": prompt.ErrRecentlyUnanswered} {
		t.Run(name, func(t *testing.T) {
			server, store := serverWithDefaults(unansweredAsker{err: err}, defaults)

			rule, askErr := server.AskRule(context.Background(), curlConnection())

			if askErr != nil {
				t.Fatalf("AskRule() error = %v, want the default rule", askErr)
			}
			if rule.GetAction() != "allow" || rule.GetDuration() != "until restart" {
				t.Errorf("rule = %s %s, want allow until restart", rule.GetAction(), rule.GetDuration())
			}
			operands := map[string]string{}
			for _, operator := range rule.GetOperator().GetList() {
				operands[operator.GetOperand()] = operator.GetData()
			}
			if operands["dest.host"] != "example.org" || operands["dest.port"] != "443" {
				t.Errorf("operators = %v, want dest.host example.org and dest.port 443", operands)
			}
			if listed := store.List(); len(listed) != 1 || listed[0].GetName() != rule.GetName() {
				t.Errorf("listed rules = %v, want the kept default rule", listed)
			}
		})
	}
}

func TestUnansweredOnceDefaultIsNotListed(t *testing.T) {
	server, store := serverWithDefaults(unansweredAsker{err: prompt.ErrUnanswered}, prompt.Defaults{Action: prompt.Deny, Duration: prompt.Once, Target: prompt.TargetApp})

	rule, err := server.AskRule(context.Background(), curlConnection())

	if err != nil || rule.GetAction() != "deny" || rule.GetDuration() != "once" {
		t.Fatalf("AskRule() = %v, %v, want deny once", rule, err)
	}
	if len(store.List()) != 0 {
		t.Errorf("a once rule is listed: %v", store.List())
	}
}

func TestSubscribeGivesTheDaemonThePromptDefaultAction(t *testing.T) {
	server, _ := serverWithDefaults(nil, prompt.Defaults{Action: prompt.Reject, Duration: prompt.Once, Target: prompt.TargetApp})
	config := &protocol.ClientConfig{Config: `{"DefaultAction":"allow","LogLevel":2}`, LogLevel: 2, IsFirewallRunning: true}

	reply, err := server.Subscribe(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}

	var replied struct{ DefaultAction string }
	if err := json.Unmarshal([]byte(reply.GetConfig()), &replied); err != nil {
		t.Fatal(err)
	}
	if replied.DefaultAction != "reject" {
		t.Errorf("reply DefaultAction = %q, want reject", replied.DefaultAction)
	}
	mirrored := server.parts.DaemonSettings.Current()
	if mirrored.DefaultAction != prompt.Allow || mirrored.LogLevel != daemonsettings.LogImportant {
		t.Errorf("mirror = %+v, want the daemon's own allow and important", mirrored)
	}
}
