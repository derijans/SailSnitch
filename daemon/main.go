/*   Copyright (C) 2018      Simone Margaritelli
//                 2021      themighty1
//                 2022      calesanz
//				   2024      Nolan Carouge
//                 2019-2025 Gustavo Iñiguez Goia
//
//   This file is part of OpenSnitch.
//
//   OpenSnitch is free software: you can redistribute it and/or modify
//   it under the terms of the GNU General Public License as published by
//   the Free Software Foundation, either version 3 of the License, or
//   (at your option) any later version.
//
//   OpenSnitch is distributed in the hope that it will be useful,
//   but WITHOUT ANY WARRANTY; without even the implied warranty of
//   MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
//   GNU General Public License for more details.
//
//   You should have received a copy of the GNU General Public License
//   along with OpenSnitch.  If not, see <http://www.gnu.org/licenses/>.
*/

package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	golog "log"
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"syscall"
	"time"

	"sailsnitch/daemon/core"
	"sailsnitch/daemon/firewall"
	"sailsnitch/daemon/log"
	"sailsnitch/daemon/log/loggers"
	"sailsnitch/daemon/netfilter"
	"sailsnitch/daemon/procmon/monitor"
	"sailsnitch/daemon/rule"
	"sailsnitch/daemon/statistics"
	"sailsnitch/daemon/ui"
	"sailsnitch/daemon/ui/config"
)

var (
	showVersion       = false
	checkRequirements = false
	procmonMethod     = ""
	logFile           = ""
	logUTC            = true
	logMicro          = false
	rulesPath         = ""
	configFile        = "/etc/sailsnitch/default-config.json"
	aliasFile         = "/etc/sailsnitch/network_aliases.json"
	fwConfigFile      = ""
	noLiveReload      = false
	queueNum          = 0
	workers           = 16
	debug             = false
	warning           = false
	important         = false
	errorlog          = false

	uiSocket = ""
	uiClient = (*ui.Client)(nil)

	cpuProfile = ""
	memProfile = ""
	traceFile  = ""
	memFile    *os.File

	ctx       = (context.Context)(nil)
	cancel    = (context.CancelFunc)(nil)
	rules     = (*rule.Loader)(nil)
	stats     = (*statistics.Statistics)(nil)
	queue     = (*netfilter.Queue)(nil)
	pktChan   = (<-chan netfilter.Packet)(nil)
	wrkChan   = (chan netfilter.Packet)(nil)
	loggerMgr *loggers.LoggerManager
)

func init() {
	flag.BoolVar(&showVersion, "version", debug, "Show daemon version of this executable and exit.")
	flag.BoolVar(&checkRequirements, "check-requirements", debug, "Check system requirements for incompatibilities.")
	flag.BoolVar(&removeInterception, "remove-interception-rules", removeInterception, "Remove the interception rules a stopped daemon left behind, then exit.")

	flag.StringVar(&procmonMethod, "process-monitor-method", procmonMethod, "Only proc is supported.")
	flag.StringVar(&uiSocket, "ui-socket", uiSocket, "Path the UI gRPC service listener (https://github.com/grpc/grpc/blob/master/doc/naming.md).")
	flag.IntVar(&queueNum, "queue-num", queueNum, "Netfilter queue number.")
	flag.IntVar(&workers, "workers", workers, "Number of concurrent workers.")
	flag.BoolVar(&noLiveReload, "no-live-reload", debug, "Disable rules live reloading.")

	flag.StringVar(&rulesPath, "rules-path", rulesPath, "Path to load JSON rules from.")
	flag.StringVar(&configFile, "config-file", configFile, "Path to the daemon configuration file.")
	flag.StringVar(&fwConfigFile, "fw-config-file", fwConfigFile, "Path to the system fw configuration file.")
	flag.StringVar(&logFile, "log-file", logFile, "Write logs to this file instead of the standard output.")
	flag.BoolVar(&logUTC, "log-utc", logUTC, "Write logs output with UTC timezone (enabled by default).")
	flag.BoolVar(&logMicro, "log-micro", logMicro, "Write logs output with microsecond timestamp (disabled by default).")
	flag.BoolVar(&debug, "debug", debug, "Enable debug level logs.")
	flag.BoolVar(&warning, "warning", warning, "Enable warning level logs.")
	flag.BoolVar(&important, "important", important, "Enable important level logs.")
	flag.BoolVar(&errorlog, "error", errorlog, "Enable error level logs.")

	flag.StringVar(&cpuProfile, "cpu-profile", cpuProfile, "Write CPU profile to this file.")
	flag.StringVar(&memProfile, "mem-profile", memProfile, "Write memory profile to this file.")
	flag.StringVar(&traceFile, "trace-file", traceFile, "Write trace file to this file.")
}

// Load configuration file from disk, by default from /etc/sailsnitch/default-config.json,
// or from the path specified by configFile.
// This configuration will be loaded again by uiClient(), in order to monitor it for changes.
func loadDiskConfiguration() (*config.Config, error) {
	if configFile == "" {
		return nil, fmt.Errorf("configuration file cannot be empty")
	}

	raw, err := config.Load(configFile)
	if err != nil || len(raw) == 0 {
		return nil, fmt.Errorf("error loading configuration %s: %s", configFile, err)
	}
	clientConfig, err := config.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("error parsing configuration %s: %s", configFile, err)
	}

	log.Info("Loading configuration file %s ...", configFile)
	return &clientConfig, nil
}

func overwriteLogging() bool {
	return debug || warning || important || errorlog || logFile != "" || logMicro
}

// overwriteFw reloads the fw with the configuration file specified via cli.
func overwriteFw(cfg *config.Config, qNum uint16, fwCfg string) {
	firewall.Reload(
		cfg.Firewall,
		fwCfg,
		cfg.FwOptions.MonitorInterval,
		cfg.FwOptions.QueueBypass,
		qNum,
	)
}

func defaultVerdict() netfilter.Verdict {
	if uiClient.DefaultAction() == rule.Allow {
		return netfilter.Accept
	}
	return netfilter.Drop
}

func setupQueues(qNum uint16) {
	var err error
	queue, err = netfilter.NewQueue(qNum, defaultVerdict)
	if err != nil {
		msg := fmt.Sprintf("Error creating queue #%d: %s", qNum, err)
		uiClient.SendWarningAlert(msg)
		log.Warning("Is sailsnitchd already running?")
		log.Fatal("%s", msg)
	}
	pktChan = queue.Packets()
	log.Info("Listening on queue number %d ...", qNum)
}

func setupLogging() {
	golog.SetOutput(io.Discard)
	if debug {
		log.SetLogLevel(log.DEBUG)
	} else if warning {
		log.SetLogLevel(log.WARNING)
	} else if important {
		log.SetLogLevel(log.IMPORTANT)
	} else if errorlog {
		log.SetLogLevel(log.ERROR)
	} else {
		log.SetLogLevel(log.INFO)
	}

	log.SetLogUTC(logUTC)
	log.SetLogMicro(logMicro)

	var logFileToUse string
	if logFile == "" {
		logFileToUse = log.StdoutFile
	} else {
		logFileToUse = logFile
	}
	log.Close()
	if err := log.OpenFile(logFileToUse); err != nil {
		log.Error("Error opening user defined log: %s %s", logFileToUse, err)
	}
}

func setupProfiling() {
	if traceFile != "" {
		log.Info("setup trace profile: %s", traceFile)
		f, err := os.Create(traceFile)
		if err != nil {
			log.Fatal("could not create trace profile: %s", err)
		}
		trace.Start(f)
	}
	if memProfile != "" {
		log.Info("setup mem profile: %s", memProfile)
		var err error
		memFile, err = os.Create(memProfile)
		if err != nil {
			log.Fatal("could not create memory profile: %s", err)
		}
	}
	if cpuProfile != "" {
		log.Info("setup cpu profile: %s", cpuProfile)
		if f, err := os.Create(cpuProfile); err != nil {
			log.Fatal("%s", err)
		} else if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal("%s", err)
		}
	}
}

func setupSignals() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT)
	go func() {
		sig := <-sigChan
		log.Raw("\n")
		log.Important("Got signal: %v", sig)
		cancel()
		time.AfterFunc(10*time.Second, func() {
			log.Error("[REVIEW] closing due to timeout")
			os.Exit(0)
		})
	}()
}

func worker(id int) {
	log.Debug("Worker #%d started.", id)
	defer log.Debug("worker #%d exit", id)
	for {
		select {
		case <-ctx.Done():
			return
		case pkt, ok := <-wrkChan:
			if !ok {
				log.Trace("worker channel closed %d", id)
				return
			}
			onPacket(pkt)
		}
	}
}

func setupWorkers() {
	log.Debug("Starting %d workers ...", workers)
	// setup the workers
	wrkChan = make(chan netfilter.Packet)
	for i := 0; i < workers; i++ {
		go worker(i)
	}
}

func doCleanup(queue *netfilter.Queue) {
	log.Info("Cleaning up ...")
	firewall.Stop()
	monitor.End()
	uiClient.Close()

	if cpuProfile != "" {
		pprof.StopCPUProfile()
	}

	if memProfile != "" {
		runtime.GC() // get up-to-date statistics
		if err := pprof.WriteHeapProfile(memFile); err != nil {
			log.Error("Could not write memory profile: %s", err)
		}
		log.Info("Writing mem profile to %s", memProfile)
		memFile.Close()
	}
	if traceFile != "" {
		trace.Stop()
	}

	queue.Close()
}

func main() {
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	flag.Parse()

	if showVersion {
		fmt.Println(core.Version)
		os.Exit(0)
	}
	if checkRequirements {
		core.CheckSysRequirements()
		os.Exit(0)
	}
	if removeInterception {
		setupLogging()
		os.Exit(removeLeftoverInterception())
	}

	setupLogging()
	setupProfiling()
	setupSignals()

	log.Important("Starting %s v%s", core.Name, core.Version)

	err := rule.LoadAliases(aliasFile)
	if err != nil {
		log.Warning("Error loading network aliases: %v", err)
	}
	log.Info("Loading network aliases from %s ...", aliasFile)

	cfg, err := loadDiskConfiguration()
	if err != nil {
		log.Fatal("%s", err)
	}

	if cfg.Rules.Path == "" {
		cfg.Rules.Path = rule.DefaultPath
	}
	log.Info("Loading rules from %s ...", cfg.Rules.Path)
	rules, err = rule.NewLoader(!noLiveReload)
	if err != nil {
		log.Fatal("%s", err)
	}
	stats = statistics.New(rules)
	loggerMgr = loggers.NewLoggerManager()
	stats.SetLoggers(loggerMgr)
	uiClient = ui.NewClient(uiSocket, configFile, stats, rules, loggerMgr)
	setupQuestions()

	qNum := queueNumber(cfg)
	log.Info("Using queue number %d ...", qNum)

	setupWorkers()
	setupQueues(qNum)

	// queue and firewall rules should be ready by now

	uiClient.Connect()

	// overwrite configuration options with the ones specified from the cli

	if overwriteLogging() {
		setupLogging()
	}

	if fwConfigFile != "" {
		log.Info("Reloading fw rules from %s, queue %d ...", fwConfigFile, qNum)
		overwriteFw(cfg, qNum, fwConfigFile)
	}
	log.Info("Using system fw configuration %s ...", fwConfigFile)

	if rulesPath != "" {
		log.Info("Reloading rules from %s ...", rulesPath)
		if err := rules.Reload(rulesPath); err != nil {
			log.Fatal("Error loading rules path %s", rulesPath)
		}
	}

	// overwrite monitor method from configuration if the user has passed
	// the option via command line.
	if procmonMethod != "" {
		log.Info("Reloading proc monitor (%s) ...", procmonMethod)
		monitor.ReconfigureMonitorMethod(procmonMethod)
	}

	log.Info("Running on netfilter queue #%d ...", qNum)
	for {
		select {
		case <-ctx.Done():
			goto Exit
		case pkt, ok := <-pktChan:
			if !ok {
				goto Exit
			}
			wrkChan <- pkt
		}
	}
Exit:
	close(wrkChan)
	doCleanup(queue)
	os.Exit(0)
}
