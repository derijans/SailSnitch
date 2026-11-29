package monitor

import (
	"context"

	"sailsnitch/daemon/log"
	netlinkProcmon "sailsnitch/daemon/netlink/procmon"
	"sailsnitch/daemon/procmon"
)

const procEventWorkers = 4

var (
	cacheMonitorsRunning  = false
	netlinkProcmonRunning = false
	ctx, cancelTasks      = context.WithCancel(context.Background())
)

func startProcMonitors() {
	if !netlinkProcmonRunning {
		ctx, cancelTasks = context.WithCancel(context.Background())
		for range procEventWorkers {
			go procmon.MonitorProcEvents(ctx.Done())
		}
		go netlinkProcmon.ProcEventsMonitor(ctx.Done())
		netlinkProcmonRunning = true
	}
}

func stopProcMonitors() {
	if netlinkProcmonRunning {
		cancelTasks()
		netlinkProcmonRunning = false
	}
}

// ReconfigureMonitorMethod restarts the process monitor.
// Only the proc method is supported; any other method falls back to it.
func ReconfigureMonitorMethod(newMonitorMethod string) {
	End()
	if newMonitorMethod != procmon.MethodProc {
		log.Warning("process monitor method %q is not supported, using %s", newMonitorMethod, procmon.MethodProc)
	}
	Init()
}

// End stops the way of parsing new connections.
func End() {
	log.Debug("monitor.End()")
	stopProcMonitors()
}

// Init starts the proc monitor.
func Init() {
	if !cacheMonitorsRunning {
		go procmon.CacheCleanerTask()
		cacheMonitorsRunning = true
	}
	startProcMonitors()
	log.Info("Process monitor method /proc")
	procmon.SetMonitorMethod(procmon.MethodProc)
}
