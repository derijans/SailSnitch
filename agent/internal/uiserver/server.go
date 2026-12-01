// SPDX-License-Identifier: GPL-3.0-or-later

// Package uiserver implements the OpenSnitch UI gRPC service that the
// daemon connects to.
package uiserver

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"sailsnitch/agent/internal/daemonlink"
	"sailsnitch/agent/internal/daemonsettings"
	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/recent"
	"sailsnitch/agent/internal/rules"
)

const onceDuration = "once"

// Asker asks the user about a connection.
type Asker interface {
	Ask(ctx context.Context, connection *protocol.Connection) (prompt.Answer, prompt.Question, error)
}

// PromptDefaults gives the answer for questions nobody answers.
type PromptDefaults interface {
	PromptDefaults() prompt.Defaults
}

// Parts are the agent parts the server works with.
type Parts struct {
	Asker          Asker
	Defaults       PromptDefaults
	Rules          *rules.Store
	Events         *recent.Events
	Daemon         *daemonlink.Link
	DaemonSettings *daemonsettings.Mirror
}

// Server serves the daemon.
type Server struct {
	protocol.UnimplementedUIServer

	parts  Parts
	sendMu sync.Mutex
}

// New returns a server built from parts.
func New(parts Parts) *Server {
	return &Server{parts: parts}
}

// Ping records the daemon's latest connection events.
func (s *Server) Ping(_ context.Context, request *protocol.PingRequest) (*protocol.PingReply, error) {
	s.parts.Events.Update(request.GetStats().GetEvents())
	return &protocol.PingReply{Id: request.GetId()}, nil
}

// AskRule prompts the user. A question nobody answers gets the prompt
// defaults, as an OpenSnitch pop-up that times out does.
func (s *Server) AskRule(ctx context.Context, connection *protocol.Connection) (*protocol.Rule, error) {
	answer, question, err := s.parts.Asker.Ask(ctx, connection)
	if errors.Is(err, prompt.ErrUnanswered) {
		rule := s.parts.Defaults.PromptDefaults().AnswerFor(question).Rule(question)
		logUnansweredQuestion(ctx, connection, err, rule)
		s.keep(rule)
		return rule, nil
	}
	if err != nil {
		logFailedQuestion(ctx, connection, err)
		return nil, status.Error(codes.Unavailable, err.Error())
	}
	rule := answer.Rule(question)
	logAnsweredQuestion(ctx, connection, rule)
	s.keep(rule)
	return rule, nil
}

// Subscribe receives the daemon's configuration and rules, and returns it
// with the prompt default action as the daemon's action while connected.
func (s *Server) Subscribe(_ context.Context, config *protocol.ClientConfig) (*protocol.ClientConfig, error) {
	slog.Info("daemon subscribed", "name", config.GetName(), "version", config.GetVersion(), "rules", len(config.GetRules()))
	s.parts.Rules.ReplaceAll(config.GetRules())
	s.parts.DaemonSettings.Update(config)
	reply, err := daemonsettings.SubscribeReply(config, s.parts.Defaults.PromptDefaults().Action)
	if err != nil {
		slog.Warn("daemon keeps its own default action", "error", err)
		return config, nil
	}
	return reply, nil
}

// Notifications keeps the stream that carries changes to the daemon.
func (s *Server) Notifications(stream protocol.UI_NotificationsServer) error {
	disconnect := s.parts.Daemon.Connect(func(notification *protocol.Notification) error {
		s.sendMu.Lock()
		defer s.sendMu.Unlock()
		return stream.Send(notification)
	})
	defer disconnect()
	for {
		reply, err := stream.Recv()
		if err != nil {
			slog.Info("daemon notification stream closed", "error", err)
			return nil
		}
		if reply.GetCode() == protocol.NotificationReplyCode_ERROR {
			slog.Warn("daemon rejected a change", "id", reply.GetId(), "reason", reply.GetData())
		}
		s.parts.Daemon.Acknowledge(reply)
	}
}

// PostAlert logs daemon alerts.
func (s *Server) PostAlert(_ context.Context, alert *protocol.Alert) (*protocol.MsgResponse, error) {
	slog.Info("daemon alert", "type", alert.GetType().String(), "what", alert.GetWhat().String(), "text", alert.GetText())
	return &protocol.MsgResponse{Id: alert.GetId()}, nil
}

func (s *Server) keep(rule *protocol.Rule) {
	if rule.GetDuration() != onceDuration {
		s.parts.Rules.Remember(rule)
	}
}
