package main

import (
	"fmt"

	"github.com/shirou/gopsutil/mem"
	"github.com/shirou/gopsutil/v4/process"
)

func print_mem_usage() {
	v, _ := mem.VirtualMemory()
	fmt.Printf("Total: %v, Available: %v, UsedPercent:%f%%\n", v.Total, v.Available, v.UsedPercent)
}

func get_current_processes(activeProcesses map[ProcessKey]string) error {
	processes, errProcess := process.Processes()

	if errProcess != nil {
		return errProcess
	}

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

	return nil
}
