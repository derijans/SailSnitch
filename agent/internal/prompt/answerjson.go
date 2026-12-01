// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"fmt"
	"strings"

	"sailsnitch/agent/internal/strictjson"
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
	var decoded answerJSON
	if err := strictjson.Decode(raw, maxAnswerJSONBytes, &decoded); err != nil {
		return Answer{}, fmt.Errorf("answer: %w", err)
	}
	answer := Answer{
		Action:    Action(decoded.Action),
		Duration:  Duration(decoded.Duration),
		Target:    Target(decoded.Target),
		Domain:    strings.ToLower(decoded.Domain),
		AlsoMatch: Fields(decoded.AlsoMatch),
	}
	if err := answer.validateFor(question); err != nil {
		return Answer{}, err
	}
	return answer, nil
}

// Fields converts field names to fields.
func Fields(names []string) []Field {
	var fields []Field
	for _, name := range names {
		fields = append(fields, Field(name))
	}
	return fields
}
