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

	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
	"sailsnitch/agent/internal/recent"
	"sailsnitch/agent/internal/rules"
)

const alwaysDuration = "always"

// Asker asks the user about a connection.
type Asker interface {
	Ask(ctx context.Context, connection *protocol.Connection) (prompt.Answer, prompt.Question, error)
}

// Server serves the daemon.
type Server struct {
	protocol.UnimplementedUIServer

	asker  Asker
	rules  *rules.Store
	events *recent.Events

	sendMu sync.Mutex
}

// New returns a server that asks through asker and tracks rules and events.
func New(asker Asker, store *rules.Store, events *recent.Events) *Server {
	return &Server{asker: asker, rules: store, events: events}
}

// Ping records the daemon's latest connection events.
func (s *Server) Ping(_ context.Context, request *protocol.PingRequest) (*protocol.PingReply, error) {
	s.events.Update(request.GetStats().GetEvents())
	return &protocol.PingReply{Id: request.GetId()}, nil
}

// AskRule prompts the user. Without an answer the daemon applies its
// default action.
func (s *Server) AskRule(ctx context.Context, connection *protocol.Connection) (*protocol.Rule, error) {
	answer, question, err := s.asker.Ask(ctx, connection)
	if errors.Is(err, prompt.ErrUnanswered) {
		logUnansweredQuestion(ctx, connection, err)
		return nil, status.Error(codes.DeadlineExceeded, err.Error())
	}
	if err != nil {
		logFailedQuestion(ctx, connection, err)
		return nil, status.Error(codes.Unavailable, err.Error())
	}
	rule := answer.Rule(question)
	logAnsweredQuestion(ctx, connection, rule)
	if rule.GetDuration() == alwaysDuration {
		s.rules.Remember(rule)
	}
	return rule, nil
}

// Subscribe receives the daemon's configuration and rules.
func (s *Server) Subscribe(_ context.Context, config *protocol.ClientConfig) (*protocol.ClientConfig, error) {
	slog.Info("daemon subscribed", "name", config.GetName(), "version", config.GetVersion(), "rules", len(config.GetRules()))
	s.rules.ReplaceAll(config.GetRules())
	return config, nil
}

// Notifications keeps the stream that carries rule changes to the daemon.
func (s *Server) Notifications(stream protocol.UI_NotificationsServer) error {
	disconnect := s.rules.Connect(func(notification *protocol.Notification) error {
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
		s.rules.Acknowledge(reply)
	}
}

// PostAlert logs daemon alerts.
func (s *Server) PostAlert(_ context.Context, alert *protocol.Alert) (*protocol.MsgResponse, error) {
	slog.Info("daemon alert", "type", alert.GetType().String(), "what", alert.GetWhat().String(), "text", alert.GetText())
	return &protocol.MsgResponse{Id: alert.GetId()}, nil
}
