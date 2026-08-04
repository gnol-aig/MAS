package main

import (
	"log"
	"time"

	"github.com/fsnotify/fsnotify"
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
		log.Println("Error: Failed to get list of the processes")
		return
	}

	go func() {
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
					processName, errName := p.Name()
					cwd, errCwd := p.Cwd()
					cmd, errCmd := p.Cmdline()
					ppid, errPpid := p.Ppid()

					if errName != nil || errCmd != nil || errCwd != nil || errPpid != nil {
						log.Println("Warning: failed to get information of the process")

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

					log.Printf("+ %d %d %s %s %s\n", pid, ppid, processName, cwd, cmd)
				}
			}

			for key, process := range activeProcesses {
				if !currentProcesses[key] {
					log.Printf("- %s %d\n", process.Name, key.PID)
					delete(activeProcesses, key)
				}
			}

			time.Sleep(1 * time.Second)
		}
	}()

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				log.Println("event:", event)
				if event.Has(fsnotify.Write) {
					log.Println("modified file:", event.Name)
				}
				if event.Has(fsnotify.Create) {
					log.Println("Create file:", event.Name)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Println("error:", err)
			}
		}
	}()

	err = watcher.Add(`C:\Users\hglon\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\Startup`)
	if err != nil {
		log.Fatal(err)
	}
	err = watcher.Add(`C:\ProgramData\Microsoft\Windows\Start Menu\Programs\Startup`)
	if err != nil {
		log.Fatal(err)
	}
	<-make(chan struct{})
}
