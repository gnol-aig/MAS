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
	var activeProcesses = make(map[ProcessKey]ProcessEvent)

	errProcess := get_current_processes(activeProcesses)
	if errProcess != nil {
		fmt.Println("Error: Failed to get list of the processes")
		return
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
				createTime, errCreateTime := p.CreateTime()
				processName, errName := p.Name()
				cwd, errCwd := p.Cwd()
				cmd, errCmd := p.Cmdline()
				pid := p.Pid
				ppid, errPpid := p.Ppid()

				if errCreateTime != nil || errName != nil || errCmd != nil || errCwd != nil || errPpid != nil {
					fmt.Println("Warning: failed to get information of the process")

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

				fmt.Printf("+ %d %d %s %s %s\n", pid, ppid, processName, cwd, cmd)
			}
		}

		for key, process := range activeProcesses {
			if !currentProcesses[key] {
				fmt.Printf("- %s %d\n", process.Name, key.PID)
				delete(activeProcesses, key)
			}
		}

		time.Sleep(1 * time.Second)
	}
}
