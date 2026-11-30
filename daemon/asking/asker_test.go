// SPDX-License-Identifier: GPL-3.0-or-later

package asking

import (
	"fmt"
	"sync"
	"testing"

	"sailsnitch/daemon/rule"
)

func TestAsksAnotherAppWhileAQuestionIsOpen(t *testing.T) {
	asker, ui, _, settled := newTestAsker(DefaultLimits)
	browsing := connectionOf(browser, "forum.sailfishos.org", 443)
	fetching := connectionOf(curl, "example.net", 443)

	if admission := asker.Submit(browsing, 1); admission != Asking {
		t.Fatalf("browser admission = %d, want Asking", admission)
	}
	ui.awaitQuestion(t)
	if admission := asker.Submit(fetching, 2); admission != Asking {
		t.Fatalf("curl admission while the browser question is open = %d, want Asking", admission)
	}
	if asked := ui.awaitQuestion(t); asked != KeyOf(fetching) {
		t.Fatalf("UI asked about %+v, want the curl connection", asked)
	}

	allowCurl := ruleWith("allow-curl", rule.Allow)
	ui.answer(KeyOf(fetching), allowCurl)
	if got := settled.await(t, 1)[2].decision; got != allowCurl {
		t.Fatalf("curl decision = %v, want its own answer while the browser question stays open", got)
	}
	ui.answer(KeyOf(browsing), nil)
	settled.await(t, 1)
}

func TestHoldsRepeatedConnectionUntilItsQuestionIsAnswered(t *testing.T) {
	asker, ui, book, settled := newTestAsker(DefaultLimits)
	first := connectionOf(curl, "example.net", 443)
	retry := connectionOf(curl, "example.net", 443)

	asker.Submit(first, 1)
	ui.awaitQuestion(t)
	if admission := asker.Submit(retry, 2); admission != Held {
		t.Fatalf("retry admission = %d, want Held", admission)
	}

	allow := ruleWith("allow-curl-example.net", rule.Allow)
	ui.answer(KeyOf(first), allow)
	byID := settled.await(t, 2)
	for id, got := range byID {
		if got.decision != allow {
			t.Errorf("connection %d decision = %v, want the answer", id, got.decision)
		}
		if got.keptAtLeast != 1 {
			t.Errorf("connection %d settled before the answer was kept", id)
		}
	}
	if kept := book.keptCount(); kept != 1 {
		t.Errorf("kept %d answers, want 1", kept)
	}
	ui.expectNoQuestion(t)
}

func TestSettlesHeldConnectionsWithTheDefaultWhenUnanswered(t *testing.T) {
	asker, ui, book, settled := newTestAsker(DefaultLimits)
	con := connectionOf(curl, "example.net", 443)

	asker.Submit(con, 1)
	ui.awaitQuestion(t)
	asker.Submit(con, 2)
	ui.answer(KeyOf(con), nil)

	for id, got := range settled.await(t, 2) {
		if got.decision != nil {
			t.Errorf("connection %d decision = %v, want the default action", id, got.decision)
		}
	}
	if kept := book.keptCount(); kept != 0 {
		t.Errorf("kept %d answers for an unanswered question", kept)
	}
}

func TestUsesARuleKeptSinceTheLookupWithoutAsking(t *testing.T) {
	asker, ui, book, settled := newTestAsker(DefaultLimits)
	keptMeanwhile := ruleWith("allow-always-curl", rule.Allow)
	book.matchRule = keptMeanwhile

	asker.Submit(connectionOf(curl, "example.net", 443), 1)

	if got := settled.await(t, 1)[1].decision; got != keptMeanwhile {
		t.Fatalf("decision = %v, want the rule kept meanwhile", got)
	}
	ui.expectNoQuestion(t)
}

func TestSettlesARetransmissionWithTheDecisionOfItsSocket(t *testing.T) {
	asker, ui, _, settled := newTestAsker(DefaultLimits)
	con := connectionOf(curl, "example.net", 443)
	denyOnce := ruleWith("deny-once", rule.Deny)

	asker.Submit(con, 1)
	ui.awaitQuestion(t)
	ui.answer(KeyOf(con), denyOnce)
	settled.await(t, 1)

	if admission := asker.Submit(connectionOf(curl, "example.net", 443), 2); admission != Repeated {
		t.Fatalf("retransmission admission = %d, want Repeated", admission)
	}
	if got := settled.await(t, 1)[2].decision; got != denyOnce {
		t.Errorf("retransmission decision = %v, want the answer for its socket", got)
	}
	ui.expectNoQuestion(t)
}

func TestAsksAgainForANewSocketAfterAnAnswer(t *testing.T) {
	asker, ui, _, settled := newTestAsker(DefaultLimits)
	con := connectionOf(curl, "example.net", 443)

	asker.Submit(con, 1)
	ui.awaitQuestion(t)
	ui.answer(KeyOf(con), ruleWith("deny-once", rule.Deny))
	settled.await(t, 1)

	newSocket := connectionOf(curl, "example.net", 443)
	newSocket.SrcPort = 40001
	if admission := asker.Submit(newSocket, 2); admission != Asking {
		t.Fatalf("new socket admission after the answer = %d, want Asking", admission)
	}
	ui.awaitQuestion(t)
	ui.answer(KeyOf(con), nil)
	settled.await(t, 1)
}

func TestConcurrentSubmissionsSettleEveryAdmittedConnectionOnce(t *testing.T) {
	const apps, destinations, retries = 6, 5, 8
	asker, ui, _, settled := newTestAsker(DefaultLimits)
	go answerEveryQuestion(ui)

	var admitted sync.WaitGroup
	var mu sync.Mutex
	settledLater := 0
	appsAsking := make(map[int]bool)
	for app := range apps {
		for destination := range destinations {
			for retry := range retries {
				id := (app*destinations+destination)*retries + retry
				admitted.Add(1)
				go func() {
					defer admitted.Done()
					identity := curl
					identity.Name = fmt.Sprintf("/usr/bin/app%d", app)
					con := connectionOf(identity, fmt.Sprintf("host%d.example", destination), 443)
					con.SrcPort = uint(40000 + app*destinations + destination)
					admission := asker.Submit(con, id)
					mu.Lock()
					defer mu.Unlock()
					if admission == Asking {
						appsAsking[app] = true
					}
					if admission == Asking || admission == Held || admission == Repeated {
						settledLater++
					}
				}()
			}
		}
	}
	admitted.Wait()
	settled.await(t, settledLater)
	if len(appsAsking) != apps {
		t.Errorf("%d of %d apps got a question", len(appsAsking), apps)
	}
}

func answerEveryQuestion(ui *heldUI) {
	for key := range ui.asked {
		ui.answer(key, ruleWith("allow-once", rule.Allow))
	}
}
