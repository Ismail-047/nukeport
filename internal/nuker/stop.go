package nuker

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ixismail/nukeport/internal/colors"
)

// gracePeriod is how long a process gets to shut down after a normal stop request
// before it is force-killed
var gracePeriod = 3 * time.Second

// pollInterval is how often we check whether a process has exited (macOS and Linux)
const pollInterval = 100 * time.Millisecond

// stopPIDs stops each process on macOS and Linux. It first sends SIGTERM, so the process can
// close connections and clean up, and only sends SIGKILL to the ones still running after gracePeriod.
// All processes are asked at once and share the same grace period.
// It returns Killed only if every process ended.
func stopPIDs(pids []string) Result {
	result := Killed

	type target struct {
		pid  string
		proc *os.Process
	}
	var pending []target

	// Step 1: ask every process to stop
	for _, pid := range pids {
		n, err := strconv.Atoi(pid)
		if err != nil {
			fmt.Printf("%s[ERROR]%s %q is not a valid PID.\n", colors.Red, colors.Reset, pid)
			result = Failed
			continue
		}

		proc, err := os.FindProcess(n)
		if err == nil {
			err = proc.Signal(syscall.SIGTERM)
		}

		switch {
		case err == nil:
			pending = append(pending, target{pid, proc})
		case processGone(err):
			fmt.Printf("%s[*]%s Process %s had already exited.\n", colors.Cyan, colors.Reset, pid)
		default:
			fmt.Printf("%s[ERROR]%s Failed to stop PID %s. You may need sudo permissions.\n", colors.Red, colors.Reset, pid)
			result = Failed
		}
	}

	if len(pending) == 0 {
		return result
	}

	fmt.Printf("%s[*]%s Asked to shut down, waiting up to %s...\n", colors.Cyan, colors.Reset, gracePeriod)

	// Step 2: wait for them to exit on their own
	deadline := time.Now().Add(gracePeriod)
	for {
		var stillRunning []target
		for _, t := range pending {
			if isRunning(t.proc) {
				stillRunning = append(stillRunning, t)
				continue
			}
			fmt.Printf("%s[*]%s BOOM! Process %s shut down cleanly.\n", colors.Green, colors.Reset, t.pid)
		}
		pending = stillRunning

		if len(pending) == 0 || !time.Now().Before(deadline) {
			break
		}
		time.Sleep(pollInterval)
	}

	// Step 3: force-kill whatever ignored the request
	for _, t := range pending {
		err := t.proc.Kill() // SIGKILL
		switch {
		case err == nil:
			fmt.Printf("%s[*]%s BOOM! Process %s didn't stop in time, so it was force-killed.\n", colors.Green, colors.Reset, t.pid)
		case processGone(err):
			fmt.Printf("%s[*]%s BOOM! Process %s shut down cleanly.\n", colors.Green, colors.Reset, t.pid)
		default:
			fmt.Printf("%s[ERROR]%s Failed to force-kill PID %s. You may need sudo permissions.\n", colors.Red, colors.Reset, t.pid)
			result = Failed
		}
	}

	return result
}

// processGone reports whether a signal error means the process no longer exists
func processGone(err error) bool {
	return errors.Is(err, os.ErrProcessDone) || errors.Is(err, syscall.ESRCH)
}

// isRunning reports whether a process is still alive (macOS and Linux).
// Signal 0 checks for existence without sending anything.
func isRunning(proc *os.Process) bool {
	if proc.Signal(syscall.Signal(0)) != nil {
		return false
	}
	// A process that has exited but hasn't been collected by its parent yet (a zombie)
	// still answers signal 0, but it is no longer running anything
	return !isZombie(proc.Pid)
}

// isZombie reports whether a process has exited but is still waiting for its parent to collect it.
// Only Linux exposes this cheaply through /proc, so on other systems it always returns false.
func isZombie(pid int) bool {
	if runtime.GOOS != "linux" {
		return false
	}

	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return false
	}
	return procState(string(data)) == 'Z'
}

// procState returns the state letter (R, S, Z, ...) from the contents of /proc/<pid>/stat,
// or 0 if it can't be found.
//
// The file looks like "1234 (process name) S ...". The state letter comes right after the
// last closing parenthesis, because the name itself may contain spaces or ')'.
func procState(stat string) byte {
	end := strings.LastIndex(stat, ")")
	if end == -1 || end+2 >= len(stat) {
		return 0
	}
	return stat[end+2]
}

// stopWindowsPID stops a process on Windows. It first runs 'taskkill' without /F, which asks
// the process to close (it sends a close message to its windows), and waits up to gracePeriod.
// If the process refuses or doesn't exit in time, it runs 'taskkill /F'.
//
// Console programs without a window, such as most dev servers, can't receive that close
// message, so taskkill refuses straight away and they are force-killed without waiting.
func stopWindowsPID(pid string) Result {

	// Open the process before asking it to stop, so we can wait on it even if it exits immediately.
	// If we can't open it (for example it belongs to an administrator), skip straight to /F.
	var proc *os.Process
	if n, err := strconv.Atoi(pid); err == nil {
		proc, err = os.FindProcess(n)

		// OpenProcess fails with ERROR_INVALID_PARAMETER (87) when no process has this PID,
		// for example because it exited while the user was answering the prompt
		if errors.Is(err, syscall.Errno(87)) {
			fmt.Printf("%s[*]%s Process %s had already exited.\n", colors.Cyan, colors.Reset, pid)
			return Killed
		}
	}

	askedNicely := false

	if proc != nil {
		defer proc.Release()

		if exec.Command("taskkill", "/PID", pid).Run() == nil {
			askedNicely = true
			fmt.Printf("%s[*]%s Asked to shut down, waiting up to %s...\n", colors.Cyan, colors.Reset, gracePeriod)

			if waitForExit(proc, gracePeriod) {
				fmt.Printf("%s[*]%s BOOM! Process %s shut down cleanly.\n", colors.Green, colors.Reset, pid)
				return Killed
			}
		}
	}

	killErr := exec.Command("taskkill", "/F", "/PID", pid).Run()

	// taskkill also fails when the process has already exited, which isn't a failure for us.
	// An exited process can still be opened while something holds a handle to it, so check that.
	if killErr != nil && proc != nil && waitForExit(proc, 100*time.Millisecond) {
		fmt.Printf("%s[*]%s Process %s had already exited.\n", colors.Cyan, colors.Reset, pid)
		return Killed
	}

	if killErr != nil {
		fmt.Printf("%s[ERROR]%s Failed to kill PID %s. You might need to run your terminal as Administrator.\n", colors.Red, colors.Reset, pid)
		return Failed
	}

	if askedNicely {
		fmt.Printf("%s[*]%s BOOM! Process %s didn't stop in time, so it was force-killed.\n", colors.Green, colors.Reset, pid)
	} else {
		fmt.Printf("%s[*]%s BOOM! Process %s nuked successfully.\n", colors.Green, colors.Reset, pid)
	}
	return Killed
}

// waitForExit waits up to timeout for a process to exit and reports whether it did (Windows).
// On Windows, Wait works on any process we have opened, not only our own children.
func waitForExit(proc *os.Process, timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		proc.Wait()
		close(done)
	}()

	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}
