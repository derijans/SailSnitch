// SPDX-License-Identifier: GPL-3.0-or-later

// Package strictjson decodes JSON objects from untrusted callers: no unknown
// or repeated keys, no data after the object, and a size limit.
package strictjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Decode reads exactly one JSON object of at most maxBytes into target.
func Decode(raw []byte, maxBytes int, target any) error {
	if len(raw) > maxBytes {
		return fmt.Errorf("longer than %d bytes", maxBytes)
	}
	if err := rejectRepeatedKeys(raw); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("not valid: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("data after the object")
	}
	return nil
}

func rejectRepeatedKeys(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if opening, err := decoder.Token(); err != nil || opening != json.Delim('{') {
		return errors.New("not a JSON object")
	}
	seen := make(map[string]bool)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("not valid: %w", err)
		}
		name, _ := key.(string)
		if seen[name] {
			return fmt.Errorf("repeats %q", name)
		}
		seen[name] = true
		var skipped json.RawMessage
		if err := decoder.Decode(&skipped); err != nil {
			return fmt.Errorf("not valid: %w", err)
		}
	}
	return nil
}
