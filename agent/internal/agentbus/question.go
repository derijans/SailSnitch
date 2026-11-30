// SPDX-License-Identifier: GPL-3.0-or-later

package agentbus

import (
	"encoding/json"

	"github.com/godbus/dbus/v5"
	"google.golang.org/protobuf/encoding/protojson"

	"sailsnitch/agent/internal/prompt"
)

type questionDetails struct {
	Connection     json.RawMessage `json:"connection"`
	DeadlineUnixMs int64           `json:"deadlineUnixMs"`
}

// QuestionDetails returns an open question as JSON with the time at which
// the daemon's default action applies.
func (s *Service) QuestionDetails(token string) (string, *dbus.Error) {
	question, pending := s.broker.Pending(token)
	if !pending {
		return "", busError("UnknownQuestion", errUnknownQuestion)
	}
	connection, err := protojson.Marshal(question.Connection)
	if err != nil {
		return "", busError("Internal", err)
	}
	encoded, err := json.Marshal(questionDetails{Connection: connection, DeadlineUnixMs: question.Deadline.UnixMilli()})
	if err != nil {
		return "", busError("Internal", err)
	}
	return string(encoded), nil
}

// AnswerRule applies a full answer from the app's prompt page.
func (s *Service) AnswerRule(token, answerJSON string) *dbus.Error {
	question, pending := s.broker.Pending(token)
	if !pending {
		return busError("UnknownQuestion", errUnknownQuestion)
	}
	answer, err := prompt.DecodeAnswer([]byte(answerJSON), question)
	if err != nil {
		return busError("InvalidAnswer", err)
	}
	return s.resolve(token, answer)
}
