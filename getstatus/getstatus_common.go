// 2025 TabDock: darui3018823 All rights reserved.
// All works created by darui3018823 associated with this repository are the intellectual property of darui3018823.
// Packages and other third-party materials used in this repository are subject to their respective licenses and copyrights.

// Package getstatus provides system status collection helpers.
package getstatus

import (
	"os/exec"
	"runtime"
	"strings"
	"sync"
)

// PCStatus is the aggregated device status snapshot.
type PCStatus struct {
	PC, Battery, WAN, Uptime, CPU, Mem, GPU0, GPU1, VRAM, DriveC, MainWindow string
}

// Supported OS identifiers and standard status labels.
const (
	OSWindows = "windows"
	OSLinux   = "linux"
	OSDarwin  = "darwin"

	StatusNA    = "N/A"
	StatusError = "Error"

	FieldPC         = "PC"
	FieldBattery    = "Battery"
	FieldWAN        = "WAN"
	FieldUptime     = "Uptime"
	FieldCPU        = "CPU"
	FieldMem        = "Mem"
	FieldGPU0       = "GPU0"
	FieldGPU1       = "GPU1"
	FieldVRAM       = "VRAM"
	FieldDriveC     = "DriveC"
	FieldMainWindow = "MainWindow"
)

// runParallel executes all tasks concurrently and returns each result keyed by field name.
func runParallel(tasks map[string]func() string) map[string]string {
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		results = make(map[string]string, len(tasks))
	)

	for field, fn := range tasks {
		wg.Add(1)
		go func(field string, fn func() string) {
			defer wg.Done()
			value := fn()
			mu.Lock()
			results[field] = value
			mu.Unlock()
		}(field, fn)
	}

	wg.Wait()
	return results
}

// runCommandsParallel runs shell command strings concurrently via runPS.
func runCommandsParallel(commands map[string]string) map[string]string {
	tasks := make(map[string]func() string, len(commands))
	for field, cmd := range commands {
		cmd := cmd
		tasks[field] = func() string { return runPS(cmd) }
	}
	return runParallel(tasks)
}

// applyFields assigns collected results to the matching PCStatus fields.
func applyFields(status *PCStatus, results map[string]string) {
	targets := map[string]*string{
		FieldPC:         &status.PC,
		FieldBattery:    &status.Battery,
		FieldWAN:        &status.WAN,
		FieldUptime:     &status.Uptime,
		FieldCPU:        &status.CPU,
		FieldMem:        &status.Mem,
		FieldGPU0:       &status.GPU0,
		FieldGPU1:       &status.GPU1,
		FieldVRAM:       &status.VRAM,
		FieldDriveC:     &status.DriveC,
		FieldMainWindow: &status.MainWindow,
	}

	for field, value := range results {
		if target, ok := targets[field]; ok {
			*target = value
		}
	}
}

func runPS(cmd string) string {
	switch runtime.GOOS {
	case OSWindows:
		out, err := exec.Command("powershell", "-Command", cmd).Output()
		if err != nil {
			return StatusError
		}
		return strings.TrimSpace(string(out))
	case OSLinux, OSDarwin:
		out, err := exec.Command("sh", "-c", cmd).Output()
		if err != nil {
			return StatusError
		}
		return strings.TrimSpace(string(out))
	default:
		return StatusNA
	}
}
