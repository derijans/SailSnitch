// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const maxAnswerJSONBytes = 2048

type answerJSON struct {
	Action    string   `json:"action"`
	Duration  string   `json:"duration"`
	Target    string   `json:"target"`
	Domain    string   `json:"domain"`
	AlsoMatch []string `json:"alsoMatch"`
}

// DecodeAnswer reads and validates a full answer for question. Every rule
// value comes from the question; the answer only selects among them.
func DecodeAnswer(raw []byte, question Question) (Answer, error) {
	decoded, err := decodeStrictly(raw)
	if err != nil {
		return Answer{}, err
	}
	answer := Answer{
		Action:   Action(decoded.Action),
		Duration: Duration(decoded.Duration),
		Target:   Target(decoded.Target),
		Domain:   strings.ToLower(decoded.Domain),
	}
	for _, field := range decoded.AlsoMatch {
		answer.AlsoMatch = append(answer.AlsoMatch, Field(field))
	}
	if err := answer.validateFor(question); err != nil {
		return Answer{}, err
	}
	return answer, nil
}

func decodeStrictly(raw []byte) (answerJSON, error) {
	if len(raw) > maxAnswerJSONBytes {
		return answerJSON{}, fmt.Errorf("answer is longer than %d bytes", maxAnswerJSONBytes)
	}
	if err := rejectDuplicateKeys(raw); err != nil {
		return answerJSON{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var decoded answerJSON
	if err := decoder.Decode(&decoded); err != nil {
		return answerJSON{}, fmt.Errorf("answer is not valid: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return answerJSON{}, errors.New("answer has data after the object")
	}
	return decoded, nil
}

func rejectDuplicateKeys(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if opening, err := decoder.Token(); err != nil || opening != json.Delim('{') {
		return errors.New("answer is not a JSON object")
	}
	seen := make(map[string]bool)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("answer is not valid: %w", err)
		}
		name, _ := key.(string)
		if seen[name] {
			return fmt.Errorf("answer repeats %q", name)
		}
		seen[name] = true
		var skipped json.RawMessage
		if err := decoder.Decode(&skipped); err != nil {
			return fmt.Errorf("answer is not valid: %w", err)
		}
	}
	return nil
}
