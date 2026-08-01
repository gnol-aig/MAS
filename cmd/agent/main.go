package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

type ProcessKey struct {
	PID        int32
	CreateTime int64
}

func main() {
	var activeProcesses = make(map[ProcessKey]string)

	processes, _ := process.Processes()
	for _, p := range processes {
		createTime, err := p.CreateTime()
		if err != nil {
			continue
		}

		processName, err := p.Name()
		if err != nil {
			continue
		}

		pid := p.Pid

		key := ProcessKey{PID: pid, CreateTime: createTime}
		activeProcesses[key] = processName
	}

	for {
		processes, _ := process.Processes()
		var currentProcesses = make(map[ProcessKey]bool)

		for _, p := range processes {
			pid := p.Pid
			createTime, err := p.CreateTime()
			if err != nil {
				continue
			}

			key := ProcessKey{PID: pid, CreateTime: createTime}
			currentProcesses[key] = true

			if _, ok := activeProcesses[key]; !ok {
				processName, err := p.Name()
				if err != nil {
					continue
				}
				activeProcesses[key] = processName
				ppid, errPpid := p.Ppid()
				cwd, errCwd := p.Cwd()
				cmd, errCmd := p.Cmdline()
				if errPpid != nil || errCwd != nil || errCmd != nil {
					fmt.Println("Warning: failed to get information of the process")
				}
				fmt.Printf("+ %d %d %s %s %s\n", pid, ppid, processName, cwd, cmd)
			}
		}

		for key, name := range activeProcesses {
			if !currentProcesses[key] {
				fmt.Printf("- %s %d\n", name, key.PID)
				delete(activeProcesses, key)
			}
		}

		time.Sleep(1 * time.Second)
	}
}
