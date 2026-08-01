package main

import (
	"fmt"

	"github.com/shirou/gopsutil/mem"
)

func print_mem_usage() {
	v, _ := mem.VirtualMemory()
	fmt.Printf("Total: %v, Available: %v, UsedPercent:%f%%\n", v.Total, v.Available, v.UsedPercent)
}
