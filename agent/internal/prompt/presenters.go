// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

// Presenters shows a question through every presenter. If one fails, the
// ones already shown are withdrawn.
type Presenters []Presenter

// Present shows question through all presenters.
func (presenters Presenters) Present(question Question) (func(), error) {
	withdrawals := make([]func(), 0, len(presenters))
	withdrawAll := func() {
		for _, withdraw := range withdrawals {
			withdraw()
		}
	}
	for _, presenter := range presenters {
		withdraw, err := presenter.Present(question)
		if err != nil {
			withdrawAll()
			return nil, err
		}
		withdrawals = append(withdrawals, withdraw)
	}
	return withdrawAll, nil
}
