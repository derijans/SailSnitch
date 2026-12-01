// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import "time"

// Timing gives the current prompt timeout and quiet period.
type Timing interface {
	PromptTimeout() time.Duration
	QuietPeriod() time.Duration
}
