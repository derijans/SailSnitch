// SPDX-License-Identifier: GPL-3.0-or-later

// Package nemo shows connection prompts as Sailfish OS (Nemo) notifications
// whose buttons call the agent back over the session bus.
package nemo

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/godbus/dbus/v5"

	"sailsnitch/agent/internal/prompt"
)

const (
	notificationsService       = "org.freedesktop.Notifications"
	notificationsPath          = "/org/freedesktop/Notifications"
	notifyMethod               = notificationsService + ".Notify"
	closeMethod                = notificationsService + ".CloseNotification"
	applicationName            = "SailSnitch"
	owner                      = "sailsnitch-agent"
	icon                       = "icon-lock-warning"
	bannerPriority       int32 = 120
	criticalUrgency      byte  = 2
)

// Methods called by the notification: buttons answer the agent, tapping the
// notification shows the question in the app.
const (
	AnswerMethod       = "Answer"
	ShowQuestionMethod = "ShowQuestion"
	QuickAllow         = "allow"
	QuickDeny          = "deny"
)

// ActionTarget is the D-Bus object that receives notification actions.
type ActionTarget struct {
	Service   string
	Path      string
	Interface string
}

// ActionTargets split the notification actions between agent and app.
// Lipstick starts or raises the app only when Details names the app's
// sailjail bus name, so Answers must never name it.
type ActionTargets struct {
	Answers ActionTarget
	Details ActionTarget
}

// DisplayNames gives a human readable name for an app identity.
type DisplayNames interface {
	DisplayName(identity string) string
}

// Notifier presents prompt questions as notifications.
type Notifier struct {
	bus     *dbus.Conn
	targets ActionTargets
	names   DisplayNames
	timeout time.Duration
}

// NewNotifier returns a notifier on the session bus.
func NewNotifier(bus *dbus.Conn, targets ActionTargets, names DisplayNames, timeout time.Duration) *Notifier {
	return &Notifier{bus: bus, targets: targets, names: names, timeout: timeout}
}

// Present shows the question until the returned function withdraws it.
func (n *Notifier) Present(question prompt.Question) (func(), error) {
	summary := fmt.Sprintf("%s wants to connect", n.names.DisplayName(question.App()))
	body := fmt.Sprintf("%s:%d (%s)", question.Destination(), question.Connection.GetDstPort(), question.Connection.GetProtocol())
	actions := []string{"default", "", QuickAllow, "Allow", QuickDeny, "Deny"}
	var id uint32
	call := n.bus.Object(notificationsService, notificationsPath).Call(notifyMethod, 0,
		applicationName, uint32(0), icon, summary, body, actions, n.hints(question, summary, body), int32(n.timeout.Milliseconds()))
	if err := call.Store(&id); err != nil {
		return nil, fmt.Errorf("show notification: %w", err)
	}
	return func() { n.close(id) }, nil
}

func (n *Notifier) hints(question prompt.Question, summary, body string) map[string]dbus.Variant {
	return map[string]dbus.Variant{
		"x-nemo-owner":                 dbus.MakeVariant(owner),
		"x-nemo-priority":              dbus.MakeVariant(bannerPriority),
		"urgency":                      dbus.MakeVariant(criticalUrgency),
		"x-nemo-preview-summary":       dbus.MakeVariant(summary),
		"x-nemo-preview-body":          dbus.MakeVariant(body),
		"x-nemo-remote-action-default": dbus.MakeVariant(remoteAction(n.targets.Details, ShowQuestionMethod, question.Token)),
		"x-nemo-remote-action-allow":   dbus.MakeVariant(remoteAction(n.targets.Answers, AnswerMethod, question.Token, QuickAllow)),
		"x-nemo-remote-action-deny":    dbus.MakeVariant(remoteAction(n.targets.Answers, AnswerMethod, question.Token, QuickDeny)),
	}
}

func (n *Notifier) close(id uint32) {
	call := n.bus.Object(notificationsService, notificationsPath).Call(closeMethod, 0, id)
	if call.Err != nil {
		slog.Debug("close notification", "id", id, "error", call.Err)
	}
}
