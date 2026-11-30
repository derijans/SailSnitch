// SPDX-License-Identifier: GPL-3.0-or-later

package uiserver

import (
	"context"
	"errors"
	"log/slog"

	"sailsnitch/agent/internal/prompt"
	"sailsnitch/agent/internal/protocol"
)

func logAnsweredQuestion(ctx context.Context, connection *protocol.Connection, rule *protocol.Rule) {
	logQuestion(ctx, connection, "answered",
		slog.String("action", rule.GetAction()),
		slog.String("duration", rule.GetDuration()),
		slog.String("rule", rule.GetName()))
}

func logUnansweredQuestion(ctx context.Context, connection *protocol.Connection, err error) {
	if errors.Is(err, prompt.ErrRecentlyUnanswered) {
		logQuestion(ctx, connection, "quiet_period")
		return
	}
	logQuestion(ctx, connection, "unanswered")
}

func logFailedQuestion(ctx context.Context, connection *protocol.Connection, err error) {
	logQuestion(ctx, connection, "failed", slog.Any("error", err))
}

func logQuestion(ctx context.Context, connection *protocol.Connection, outcome string, details ...slog.Attr) {
	attrs := []slog.Attr{
		slog.String("outcome", outcome),
		slog.String("app", connection.GetAppIdentity()),
		slog.Bool("verified", connection.GetAppVerified()),
		slog.Uint64("pid", uint64(connection.GetProcessId())),
		slog.String("protocol", connection.GetProtocol()),
		slog.String("dst_host", connection.GetDstHost()),
		slog.String("dst_ip", connection.GetDstIp()),
		slog.Uint64("dst_port", uint64(connection.GetDstPort())),
	}
	slog.LogAttrs(ctx, slog.LevelInfo, "question", append(attrs, details...)...)
}
