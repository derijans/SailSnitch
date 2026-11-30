// SPDX-License-Identifier: GPL-3.0-or-later

package asking

import "testing"

var smallLimits = Limits{Questions: 3, QuestionsPerApp: 2, HeldPerQuestion: 2}

func keyFor(app, destination string) Key {
	return Key{App: app, Protocol: "tcp", Destination: destination, Port: 443}
}

func TestDeskRefusesANewQuestionWhenTheAppHasTheMostOpen(t *testing.T) {
	desk := newDesk[int](smallLimits)
	desk.admit(keyFor("app:a", "one.example"), 1)
	desk.admit(keyFor("app:a", "two.example"), 2)

	if admission := desk.admit(keyFor("app:a", "three.example"), 3); admission != Busy {
		t.Errorf("third question of one app = %d, want Busy", admission)
	}
	if admission := desk.admit(keyFor("app:b", "three.example"), 4); admission != Asking {
		t.Errorf("first question of another app = %d, want Asking", admission)
	}
}

func TestDeskRefusesANewQuestionWhenTheMostAreOpen(t *testing.T) {
	desk := newDesk[int](smallLimits)
	desk.admit(keyFor("app:a", "one.example"), 1)
	desk.admit(keyFor("app:b", "one.example"), 2)
	desk.admit(keyFor("app:c", "one.example"), 3)

	if admission := desk.admit(keyFor("app:d", "one.example"), 4); admission != Busy {
		t.Errorf("question over the total limit = %d, want Busy", admission)
	}
}

func TestDeskHoldsRepeatsUpToTheLimit(t *testing.T) {
	desk := newDesk[int](smallLimits)
	key := keyFor("app:a", "one.example")
	desk.admit(key, 1)

	if admission := desk.admit(key, 2); admission != Held {
		t.Errorf("first repeat = %d, want Held", admission)
	}
	if admission := desk.admit(key, 3); admission != HoldFull {
		t.Errorf("repeat over the hold limit = %d, want HoldFull", admission)
	}
	if held := desk.close(key, ignoreHeld); len(held) != 2 || held[0] != 1 || held[1] != 2 {
		t.Errorf("closed question held %v, want [1 2]", held)
	}
}

func TestDeskFreesTheSlotsOfAClosedQuestion(t *testing.T) {
	desk := newDesk[int](smallLimits)
	first := keyFor("app:a", "one.example")
	desk.admit(first, 1)
	desk.admit(keyFor("app:a", "two.example"), 2)

	desk.close(first, ignoreHeld)

	if admission := desk.admit(keyFor("app:a", "three.example"), 3); admission != Asking {
		t.Errorf("question after one closed = %d, want Asking", admission)
	}
}

func ignoreHeld([]int) {}
