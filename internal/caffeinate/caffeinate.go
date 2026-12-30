// Package caffeinate keeps the real Mac awake with macOS's own caffeinate.
package caffeinate

import (
	"os"
	"os/exec"
	"strconv"
)

// Process is a caffeinate process that is running or stopped. The zero value
// is stopped.
type Process struct {
	command *exec.Cmd
}

// Start keeps the Mac and its display awake until Stop, or until this app
// exits for any reason.
func (process *Process) Start() error {
	command := exec.Command("/usr/bin/caffeinate", "-d", "-i", "-w", strconv.Itoa(os.Getpid()))
	if err := command.Start(); err != nil {
		return err
	}
	process.command = command
	return nil
}

// Stop lets the Mac sleep again. It does nothing when already stopped.
func (process *Process) Stop() {
	if process.command == nil {
		return
	}
	// Both errors only say that caffeinate has already exited.
	_ = process.command.Process.Kill()
	_ = process.command.Wait()
	process.command = nil
}
