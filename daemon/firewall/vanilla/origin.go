// SPDX-License-Identifier: GPL-3.0-or-later

package vanilla

import (
	"bufio"
	"bytes"
	"errors"
	"regexp"
	"strings"
	"time"
)

const (
	savedAtKey   = "saved_utc"
	osVersionKey = "VERSION_ID"
)

var osVersionPattern = regexp.MustCompile(`^[0-9A-Za-z._-]{1,32}$`)

// Origin tells when and on which OS version the backup was saved.
type Origin struct {
	SavedAt   time.Time
	OSVersion string
}

func parseOrigin(text []byte) (Origin, error) {
	values := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(text))
	for scanner.Scan() {
		key, value, found := strings.Cut(scanner.Text(), "=")
		if found {
			values[key] = strings.Trim(value, `"'`)
		}
	}
	savedAt, err := time.Parse(time.RFC3339, values[savedAtKey])
	if err != nil {
		return Origin{}, errors.New("backup origin has no valid save time")
	}
	osVersion := values[osVersionKey]
	if !osVersionPattern.MatchString(osVersion) {
		return Origin{}, errors.New("backup origin has no valid OS version")
	}
	return Origin{SavedAt: savedAt.UTC(), OSVersion: osVersion}, nil
}
