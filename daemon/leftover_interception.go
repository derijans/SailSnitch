// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"sailsnitch/daemon/firewall"
	"sailsnitch/daemon/log"
	"sailsnitch/daemon/ui/config"
)

const (
	shippedQueueNum    = 0
	shippedQueueBypass = true
	exitSuccess        = 0
	exitFailure        = 1
)

var removeInterception = false

func queueNumber(cfg *config.Config) uint16 {
	if queueNum > 0 {
		return uint16(queueNum)
	}
	return cfg.FwOptions.QueueNum
}

func removeLeftoverInterception() int {
	fwType, qNum, bypassQueue := firewall.DefaultBackend, uint16(shippedQueueNum), shippedQueueBypass
	if cfg, err := loadDiskConfiguration(); err != nil {
		log.Warning("Removing the interception rules of the shipped configuration: %s", err)
	} else {
		fwType, qNum, bypassQueue = cfg.Firewall, queueNumber(cfg), cfg.FwOptions.QueueBypass
	}
	if err := firewall.RemoveLeftoverInterception(fwType, qNum, bypassQueue); err != nil {
		log.Error("Removing the interception rules: %s", err)
		return exitFailure
	}
	return exitSuccess
}
