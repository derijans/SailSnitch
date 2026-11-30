// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"sailsnitch/agent/internal/protocol"
)

func curlQuestion() Question {
	return Question{Connection: &protocol.Connection{
		AppIdentity: "exe:/usr/bin/curl", Protocol: "tcp", DstHost: "www.example.com", DstIp: "198.51.100.7",
		DstPort: 443, UserId: 100000, ProcessId: 4242, ProcessArgs: []string{"curl", "https://www.example.com"},
	}}
}

func sandboxedQuestion() Question {
	connection := browserTo("cdn.jolla.com")
	connection.AppVerified = true
	connection.ProcessArgs = []string{"/usr/bin/sailfish-browser", "--private"}
	connection.ProcessId = 777
	return Question{Connection: connection}
}

func decodeRule(t *testing.T, raw string, question Question) *protocol.Rule {
	t.Helper()
	answer, err := DecodeAnswer([]byte(raw), question)
	if err != nil {
		t.Fatalf("DecodeAnswer(%s) = %v", raw, err)
	}
	return answer.Rule(question)
}

func expectRejected(t *testing.T, raw string, question Question) {
	t.Helper()
	if answer, err := DecodeAnswer([]byte(raw), question); err == nil {
		t.Errorf("DecodeAnswer(%s) accepted %+v", raw, answer)
	}
}

func TestFullAnswerNarrowsTargetWithAdvancedFields(t *testing.T) {
	rule := decodeRule(t, `{"action":"reject","duration":"15m","target":"app","alsoMatch":["dest.port","user.id"]}`, curlQuestion())

	if rule.Action != "reject" || rule.Duration != "15m" {
		t.Fatalf("rule = %+v, want reject for 15m", rule)
	}
	expectOperands(t, rule, "app.identity=exe:/usr/bin/curl", "dest.port=443", "user.id=100000")
}

func TestAllAppTargetsMatchOnlyTheirProperty(t *testing.T) {
	for target, want := range map[string]string{
		"dest.host": "dest.host=www.example.com",
		"dest.ip":   "dest.ip=198.51.100.7",
		"dest.port": "dest.port=443",
		"user.id":   "user.id=100000",
	} {
		rule := decodeRule(t, `{"action":"deny","duration":"always","target":"`+target+`"}`, curlQuestion())
		expectOperands(t, rule, want)
	}
}

func TestCommandLineOnlyNarrowsAVerifiedApp(t *testing.T) {
	answer := `{"action":"allow","duration":"always","target":"command"}`

	expectOperands(t, decodeRule(t, answer, sandboxedQuestion()),
		"app.identity=app:sailfish-browser", "process.command=/usr/bin/sailfish-browser --private")
	expectOperands(t, decodeRule(t, answer, curlQuestion()), "process.command=curl https://www.example.com")
}

func TestDomainTargetIsAnAnchoredQuotedPattern(t *testing.T) {
	rule := decodeRule(t, `{"action":"allow","duration":"1h","target":"domain","domain":"Jolla.com"}`, sandboxedQuestion())

	if rule.Operator.Type != typeRegexp || rule.Operator.Operand != "dest.host" {
		t.Fatalf("operator = %+v, want a dest.host regexp", rule.Operator)
	}
	pattern := regexp.MustCompile(rule.Operator.Data)
	for host, want := range map[string]bool{"jolla.com": true, "cdn.jolla.com": true, "jollaxcom": false, "evil-jolla.com": false, "jolla.com.evil": false} {
		if pattern.MatchString(host) != want {
			t.Errorf("pattern %q matches %q = %v, want %v", rule.Operator.Data, host, !want, want)
		}
	}
}

func TestDomainMustContainTheHostAndHaveTwoLabels(t *testing.T) {
	for _, domain := range []string{"com", "ample.com", "example.org", ".jolla.com", "jolla..com", "*.jolla.com"} {
		expectRejected(t, `{"action":"allow","duration":"once","target":"domain","domain":"`+domain+`"}`, sandboxedQuestion())
	}
	expectRejected(t, `{"action":"allow","duration":"once","target":"app","domain":"jolla.com"}`, sandboxedQuestion())
}

func TestProcessIDRulesMustNotOutliveTheProcess(t *testing.T) {
	for _, duration := range []string{"always", "until restart"} {
		for _, raw := range []string{
			`{"action":"allow","duration":"` + duration + `","target":"process.id"}`,
			`{"action":"allow","duration":"` + duration + `","target":"app","alsoMatch":["process.id"]}`,
		} {
			_, err := DecodeAnswer([]byte(raw), curlQuestion())
			if !errors.Is(err, errProcessRuleOutlivesProcess) {
				t.Errorf("DecodeAnswer(%s) = %v, want errProcessRuleOutlivesProcess", raw, err)
			}
		}
	}
	for _, duration := range []string{"once", "30s"} {
		rule := decodeRule(t, `{"action":"allow","duration":"`+duration+`","target":"process.id"}`, curlQuestion())
		expectOperands(t, rule, "process.id=4242")
	}
}

func TestAdvancedFieldsMustBeKnownUniqueAndPresent(t *testing.T) {
	for _, alsoMatch := range []string{
		`["dest.port","dest.port"]`,
		`["destination"]`,
		`["process.path"]`,
		`["process.hash.md5"]`,
	} {
		expectRejected(t, `{"action":"allow","duration":"once","target":"app","alsoMatch":`+alsoMatch+`}`, curlQuestion())
	}
	expectRejected(t, `{"action":"allow","duration":"once","target":"dest.port","alsoMatch":["dest.port"]}`, curlQuestion())
}

func TestChecksumIsOfferedOnlyWhenTheDaemonSendsOne(t *testing.T) {
	question := curlQuestion()
	question.Connection.ProcessChecksums = map[string]string{"process.hash.md5": "0123abcd"}

	rule := decodeRule(t, `{"action":"allow","duration":"always","target":"app","alsoMatch":["process.hash.md5"]}`, question)

	expectOperands(t, rule, "app.identity=exe:/usr/bin/curl", "process.hash.md5=0123abcd")
}

func TestTargetsNeedTheirPropertyInTheQuestion(t *testing.T) {
	question := Question{Connection: &protocol.Connection{AppIdentity: "exe:/usr/bin/ping", DstIp: "192.0.2.1"}}

	for _, target := range []string{"dest.host", "domain", "dest.port", "command", "process.id"} {
		expectRejected(t, `{"action":"deny","duration":"once","target":"`+target+`","domain":"example.com"}`, question)
	}
}

func TestAnswerJSONIsDecodedStrictly(t *testing.T) {
	question := curlQuestion()
	for _, raw := range []string{
		`{"action":"allow","duration":"once","target":"app","extra":true}`,
		`{"action":"allow","action":"deny","duration":"once","target":"app"}`,
		`{"action":"allow","duration":"once","target":"app"} {}`,
		`{"action":"allow","duration":"once"}`,
		`{"action":"drop","duration":"once","target":"app"}`,
		`{"action":"allow","duration":"forever","target":"app"}`,
		`["allow","once","app"]`,
		`{"action":"allow","duration":"once","target":"app","alsoMatch":["` + strings.Repeat("x", maxAnswerJSONBytes) + `"]}`,
	} {
		expectRejected(t, raw, question)
	}
}
