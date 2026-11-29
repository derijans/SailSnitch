// SPDX-License-Identifier: GPL-3.0-or-later

package rule

import (
	"errors"
	"fmt"
	"regexp"
)

var errInvalidRuleName = errors.New("invalid rule name")

var ruleFileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// ValidateName rejects rule names that are not plain file names,
// because a rule is saved to and deleted from <rules dir>/<name>.json.
func ValidateName(name string) error {
	if !ruleFileName.MatchString(name) {
		return fmt.Errorf("%w: %q", errInvalidRuleName, name)
	}
	return nil
}
