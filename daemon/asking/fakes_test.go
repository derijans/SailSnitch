// SPDX-License-Identifier: GPL-3.0-or-later

package asking

import (
	"net"
	"sync"
	"testing"
	"time"

	"sailsnitch/daemon/conman"
	"sailsnitch/daemon/procmon/sailfish"
	"sailsnitch/daemon/rule"
)

const waitLimit = 2 * time.Second

func connectionOf(app sailfish.Identity, host string, port uint) *conman.Connection {
	return &conman.Connection{
		Identity: app,
		Protocol: "tcp",
		DstHost:  host,
		SrcIP:    net.ParseIP("192.0.2.100"),
		SrcPort:  40000,
		DstIP:    net.ParseIP("192.0.2.1"),
		DstPort:  port,
	}
}

var (
	browser = sailfish.Identity{Kind: sailfish.SandboxedApp, Name: "sailfish-browser"}
	curl    = sailfish.Identity{Kind: sailfish.UserProcess, Name: "/usr/bin/curl"}
)

func ruleWith(name string, action rule.Action) *rule.Rule {
	return &rule.Rule{Name: name, Action: action, Enabled: true, Duration: rule.Once}
}

type heldUI struct {
	asked chan Key

	mu      sync.Mutex
	answers map[Key]chan *rule.Rule
}

func newHeldUI() *heldUI {
	return &heldUI{asked: make(chan Key, 64), answers: make(map[Key]chan *rule.Rule)}
}

func (u *heldUI) Ask(con *conman.Connection) *rule.Rule {
	key := KeyOf(con)
	u.asked <- key
	return <-u.answerChannel(key)
}

func (u *heldUI) answer(key Key, answer *rule.Rule) {
	u.answerChannel(key) <- answer
}

func (u *heldUI) answerChannel(key Key) chan *rule.Rule {
	u.mu.Lock()
	defer u.mu.Unlock()
	answers, found := u.answers[key]
	if !found {
		answers = make(chan *rule.Rule, 1)
		u.answers[key] = answers
	}
	return answers
}

func (u *heldUI) awaitQuestion(t *testing.T) Key {
	t.Helper()
	select {
	case key := <-u.asked:
		return key
	case <-time.After(waitLimit):
		t.Fatal("the UI was not asked")
		return Key{}
	}
}

func (u *heldUI) expectNoQuestion(t *testing.T) {
	t.Helper()
	select {
	case key := <-u.asked:
		t.Fatalf("the UI was asked about %+v", key)
	default:
	}
}

type memoryBook struct {
	mu        sync.Mutex
	kept      []*rule.Rule
	matchRule *rule.Rule
}

func (b *memoryBook) FindFirstMatch(*conman.Connection) *rule.Rule {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.matchRule
}

func (b *memoryBook) Keep(answer *rule.Rule) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.kept = append(b.kept, answer)
}

func (b *memoryBook) keptCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.kept)
}

type settlement struct {
	id          int
	decision    *rule.Rule
	keptAtLeast int
}

type settlements struct {
	book *memoryBook
	done chan settlement
}

func newSettlements(book *memoryBook) *settlements {
	return &settlements{book: book, done: make(chan settlement, 1024)}
}

func (s *settlements) settle(id int, decision *rule.Rule) {
	s.done <- settlement{id: id, decision: decision, keptAtLeast: s.book.keptCount()}
}

func (s *settlements) await(t *testing.T, count int) map[int]settlement {
	t.Helper()
	byID := make(map[int]settlement)
	for len(byID) < count {
		select {
		case settled := <-s.done:
			if _, twice := byID[settled.id]; twice {
				t.Fatalf("connection %d settled twice", settled.id)
			}
			byID[settled.id] = settled
		case <-time.After(waitLimit):
			t.Fatalf("settled %d of %d connections", len(byID), count)
		}
	}
	return byID
}

func newTestAsker(limits Limits) (*Asker[int], *heldUI, *memoryBook, *settlements) {
	ui := newHeldUI()
	book := &memoryBook{}
	settled := newSettlements(book)
	return NewAsker[int](limits, ui, book, settled.settle), ui, book, settled
}
