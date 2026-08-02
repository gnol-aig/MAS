package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/mem"
	"github.com/shirou/gopsutil/v4/process"
)

func print_mem_usage() {
	v, _ := mem.VirtualMemory()
	fmt.Printf("Total: %v, Available: %v, UsedPercent:%f%%\n", v.Total, v.Available, v.UsedPercent)
}

type EventType string

const (
	EventProcessStart EventType = "process_start"
	EventProcessStop  EventType = "process_stop"
)

type ProcessEvent struct {
	Type       EventType
	PID        int32
	PPID       int32
	Name       string
	ParentName string
	Cwd        string
	Cmdline    string
	CreateTime int64
	Timestamp  time.Time
}

func get_current_processes(activeProcesses map[ProcessKey]ProcessEvent) error {
	processes, errProcess := process.Processes()

	if errProcess != nil {
		return errProcess
	}

	for _, p := range processes {
		createTime, errCreateTime := p.CreateTime()
		processName, errName := p.Name()
		cwd, errCwd := p.Cwd()
		cmd, errCmd := p.Cmdline()
		pid := p.Pid
		ppid, errPpid := p.Ppid()

		key := ProcessKey{PID: pid, CreateTime: createTime}

		if errCreateTime != nil || errName != nil || errCmd != nil || errCwd != nil || errPpid != nil {
			continue
		}

		processEvent := ProcessEvent{
			Type:       EventProcessStart,
			PID:        pid,
			PPID:       ppid,
			Name:       processName,
			Cwd:        cwd,
			Cmdline:    cmd,
			CreateTime: createTime,
			Timestamp:  time.Now(),
		}
		activeProcesses[key] = processEvent
	}

	return nil
}
