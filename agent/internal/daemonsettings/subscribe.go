// SPDX-License-Identifier: GPL-3.0-or-later

package daemonsettings

import (
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/proto"

	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
)

const defaultActionKey = "DefaultAction"

// SubscribeReply is the configuration returned to a subscribing daemon. Its
// DefaultAction is the prompt default action, which the daemon applies while
// the agent is connected, as the OpenSnitch UI does in its Subscribe reply.
func SubscribeReply(config *protocol.ClientConfig, connectedAction prompt.Action) (*protocol.ClientConfig, error) {
	var document map[string]json.RawMessage
	if err := json.Unmarshal([]byte(config.GetConfig()), &document); err != nil {
		return nil, fmt.Errorf("daemon configuration is not a JSON object: %w", err)
	}
	encodedAction, err := json.Marshal(connectedAction)
	if err != nil {
		return nil, err
	}
	document[defaultActionKey] = encodedAction
	rewritten, err := json.Marshal(document)
	if err != nil {
		return nil, err
	}
	reply := proto.Clone(config).(*protocol.ClientConfig)
	reply.Config = string(rewritten)
	return reply, nil
}
