package ui

import (
	"context"

	"sailsnitch/daemon/log"
	"sailsnitch/daemon/tasks"
	taskBase "sailsnitch/daemon/tasks/base"
	"sailsnitch/daemon/ui/protocol"
)

// monitor events of the tasks manager: new task added, removed, etc.
func (c *Client) monitorTaskManager(tm *tasks.TaskManager) {
	for {
		select {
		case <-TaskMgr.Ctx.Done():
			goto Exit
		case taskEvent := <-TaskMgr.TaskAdded:
			log.Debug("Task Added: %s", taskEvent.Name)
			go c.monitorTaskEvents(
				taskEvent.Ctx,
				taskEvent.Name,
				c.streamNotifications,
				0,
				taskEvent.Task.GetID(),
				taskEvent.Task.Results(),
				taskEvent.Task.Errors(),
			)

		case taskEvent := <-TaskMgr.TaskRemoved:
			log.Debug("Task removed: %v", taskEvent.Name)
		}
	}
Exit:
}

// monitor events sent by the tasks.
func (c *Client) monitorTaskEvents(ctx context.Context, taskName string, stream protocol.UI_NotificationsClient, ntfType protocol.Action, ntfId uint64, results <-chan interface{}, errors <-chan error) {
	postMsg := func(data string, err error) {

		// when a task is loaded from disk, we don't have a notification ID to
		// identify this task on the UI. For these cases, we use a unique ID for
		// each task.
		// The notification ID sent from the UI is a timestamp, so we don't expect
		// low values here.
		if stream != nil && ntfId > 10000 {
			c.sendNotificationReply(stream, ntfType, ntfId, data, err)
		} else {
			alertType := protocol.Alert_INFO
			if err != nil {
				alertType = protocol.Alert_ERROR
			}
			c.PostAlert(
				alertType,
				protocol.Alert_GENERIC,
				protocol.Alert_SHOW_ALERT,
				protocol.Alert_MEDIUM,
				data)
			c.loggers.Log(
				taskBase.TaskNotification{Data: data, Name: taskName},
				nil,
				nil)
		}
	}

	for {
		select {
		case <-ctx.Done():
			goto Exit
		case err := <-errors:
			postMsg("", err)

		case temp := <-results:
			data, ok := temp.(string)
			if ok {
				postMsg(data, nil)
			}
		}
	}
Exit:
	// task should have already been removed via TASK_STOP
	log.Debug("[tasks] stop monitoring events %d (%d)", ntfId, ntfType)
}
