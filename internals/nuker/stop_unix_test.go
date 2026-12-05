//go:build !windows

package nuker

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// startProcess starts a command and collects it in the background when it exits,
// the way a shell would, so it doesn't linger as a zombie
func startProcess(t *testing.T, name string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting %s: %v", name, err)
	}
	go cmd.Wait()
	t.Cleanup(func() { cmd.Process.Kill() })
	time.Sleep(200 * time.Millisecond) // let it install signal handlers
	return cmd
}

func withGracePeriod(t *testing.T, d time.Duration) {
	old := gracePeriod
	gracePeriod = d
	t.Cleanup(func() { gracePeriod = old })
}

func assertGone(t *testing.T, pid int) {
	t.Helper()
	time.Sleep(100 * time.Millisecond)
	if syscall.Kill(pid, 0) == nil && !isZombie(pid) {
		t.Errorf("process %d is still running", pid)
	}
}

func TestStopPIDsStopsCleanlyWithoutWaitingTheFullGracePeriod(t *testing.T) {
	withGracePeriod(t, 2*time.Second)
	cmd := startProcess(t, "sleep", "30") // sleep exits on SIGTERM
	pid := cmd.Process.Pid

	start := time.Now()
	if got := stopPIDs([]string{strconv.Itoa(pid)}); got != Killed {
		t.Fatalf("stopPIDs = %v, want Killed", got)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("took %s, want well under the 2s grace period", elapsed)
	}
	assertGone(t, pid)
}

func TestStopPIDsForceKillsAProcessThatIgnoresSIGTERM(t *testing.T) {
	withGracePeriod(t, 500*time.Millisecond)
	// 'trap "" TERM' makes the shell ignore SIGTERM, and exec passes that on to sleep
	cmd := startProcess(t, "sh", "-c", `trap "" TERM; exec sleep 30`)
	pid := cmd.Process.Pid

	start := time.Now()
	if got := stopPIDs([]string{strconv.Itoa(pid)}); got != Killed {
		t.Fatalf("stopPIDs = %v, want Killed", got)
	}
	if elapsed := time.Since(start); elapsed < 500*time.Millisecond {
		t.Errorf("took %s, want it to wait the 500ms grace period before forcing", elapsed)
	}
	assertGone(t, pid)
}

func TestStopPIDsHandlesSeveralProcessesInOneGracePeriod(t *testing.T) {
	withGracePeriod(t, 500*time.Millisecond)
	polite := startProcess(t, "sleep", "30")
	stubborn1 := startProcess(t, "sh", "-c", `trap "" TERM; exec sleep 30`)
	stubborn2 := startProcess(t, "sh", "-c", `trap "" TERM; exec sleep 30`)

	pids := []string{
		strconv.Itoa(polite.Process.Pid),
		strconv.Itoa(stubborn1.Process.Pid),
		strconv.Itoa(stubborn2.Process.Pid),
	}

	start := time.Now()
	if got := stopPIDs(pids); got != Killed {
		t.Fatalf("stopPIDs = %v, want Killed", got)
	}
	// The stubborn ones share one grace period instead of waiting 500ms each
	if elapsed := time.Since(start); elapsed > 900*time.Millisecond {
		t.Errorf("took %s, want about one 500ms grace period in total", elapsed)
	}
	for _, cmd := range []*exec.Cmd{polite, stubborn1, stubborn2} {
		assertGone(t, cmd.Process.Pid)
	}
}

func TestStopPIDsTreatsAnAlreadyExitedProcessAsDone(t *testing.T) {
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if got := stopPIDs([]string{strconv.Itoa(cmd.Process.Pid)}); got != Killed {
		t.Errorf("stopPIDs = %v, want Killed", got)
	}
}

func TestStopPIDsFailsWithoutPermission(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may signal any process")
	}
	// PID 1 belongs to root, so a normal user isn't allowed to signal it
	if got := stopPIDs([]string{"1"}); got != Failed {
		t.Errorf("stopPIDs = %v, want Failed", got)
	}
}
