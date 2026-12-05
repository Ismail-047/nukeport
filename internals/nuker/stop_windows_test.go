package nuker

import (
	"os/exec"
	"strconv"
	"testing"
	"time"
)

func TestStopWindowsPIDForceKillsAConsoleProcess(t *testing.T) {
	// A console program has no window, so the gentle 'taskkill' is refused and it is forced right away
	cmd := exec.Command("ping", "-n", "30", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan struct{})
	go func() {
		cmd.Wait()
		close(exited)
	}()

	start := time.Now()
	if got := stopWindowsPID(strconv.Itoa(cmd.Process.Pid)); got != Killed {
		t.Fatalf("stopWindowsPID = %v, want Killed", got)
	}

	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		cmd.Process.Kill()
		t.Fatal("process is still running")
	}

	if elapsed := time.Since(start); elapsed > gracePeriod {
		t.Errorf("took %s, want no waiting for a process that refuses the gentle request", elapsed)
	}
}

func TestStopWindowsPIDTreatsAnAlreadyExitedProcessAsDone(t *testing.T) {
	cmd := exec.Command("cmd", "/c", "exit")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if got := stopWindowsPID(strconv.Itoa(cmd.Process.Pid)); got != Killed {
		t.Errorf("stopWindowsPID = %v, want Killed", got)
	}
}

func TestStopWindowsPIDFailsForAProtectedProcess(t *testing.T) {
	// PID 4 is the Windows kernel ("System"), which no one may kill, not even an Administrator
	if got := stopWindowsPID("4"); got != Failed {
		t.Errorf("stopWindowsPID = %v, want Failed", got)
	}
}
