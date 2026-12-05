package nuker

// These tests run the parsers against real command output saved in testdata/,
// so they check the formats the tools actually print, not just hand-written samples.
//
//	netstat_windows.txt     'netstat -ano' on Windows 11, CRLF line endings kept. Listeners started for the
//	                        capture: 127.0.0.1:8080 (PID 21684) with a client connected to it (PID 14992),
//	                        [::1]:8000 (PID 6308) and 0.0.0.0:3000 (PID 12740). Trimmed to loopback and
//	                        wildcard addresses, and to the first 10 TIME_WAIT rows.
//	ss_root.txt             'ss -ltnp' as root on Debian (iproute2): every owner is visible.
//	ss_user.txt             the same sockets seen by a normal user: owners of other users' sockets are hidden.
//	                        80 is root's, 9000 is nobody's, the rest belong to the user.
//	                        3000 is held by a process named "my (dev) server", which ss prints as "my (dev".
//	lsof_t.txt              'lsof -i tcp:8000 -sTCP:LISTEN -t' with 3 forked workers on the port.
//	proc_stat_running.txt   /proc/<pid>/stat of a running process named "my (dev) server".
//	proc_stat_zombie.txt    /proc/<pid>/stat of an exited, uncollected child with the same name.

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func readFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	return string(data)
}

func TestFindListeningPIDOnRealNetstatOutput(t *testing.T) {
	output := readFixture(t, "netstat_windows.txt")

	// .gitattributes keeps testdata byte-for-byte, so the real Windows line endings must still be there
	if !strings.Contains(output, "\r\n") {
		t.Fatal("netstat_windows.txt lost its CRLF line endings; check .gitattributes")
	}

	tests := []struct {
		name string
		port string
		want string
	}{
		{"IPv4 loopback listener with a client connected", "8080", "21684"},
		{"IPv6 loopback listener", "8000", "6308"},
		{"wildcard listener next to port 3002", "3000", "12740"},
		{"other listener next to port 3000", "3002", "23388"},
		{"system listener on IPv4 and IPv6", "135", "1824"},
		{"client's own port is not a listener", "61263", ""},
		{"prefix of 8080 and 8000", "80", ""},
		{"prefix of 8000", "800", ""},
		{"prefix of 3000 and 3002", "300", ""},
		{"UDP only", "5353", ""},
		{"TIME_WAIT rows have PID 0 and are not listeners", "0", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findListeningPID(output, tt.port); got != tt.want {
				t.Errorf("findListeningPID(port %q) = %q, want %q", tt.port, got, tt.want)
			}
		})
	}
}

func TestParseSSListenersOnRealOutput(t *testing.T) {
	asRoot := readFixture(t, "ss_root.txt")
	asUser := readFixture(t, "ss_user.txt")

	tests := []struct {
		name          string
		output        string
		port          string
		wantPIDs      []string
		wantListening bool
	}{
		{"root: 3 forked workers on IPv4 and IPv6", asRoot, "8000", []string{"425", "424", "423"}, true},
		{"root: one process on IPv4 and IPv6", asRoot, "8080", []string{"422"}, true},
		{"root: port 80 is not 8000 or 8080", asRoot, "80", []string{"412"}, true},
		{"root: process name with spaces and brackets", asRoot, "3000", []string{"421"}, true},
		{"root: another user's process", asRoot, "9000", []string{"419"}, true},
		{"root: prefix of 8000", asRoot, "800", nil, false},
		{"root: no listener", asRoot, "22", nil, false},
		{"user: own workers", asUser, "8000", []string{"425", "424", "423"}, true},
		{"user: own process with an odd name", asUser, "3000", []string{"421"}, true},
		{"user: root's listener is visible but its owner is hidden", asUser, "80", nil, true},
		{"user: nobody's listener is visible but its owner is hidden", asUser, "9000", nil, true},
		{"user: no listener", asUser, "22", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pids, listening := parseSSListeners(tt.output, tt.port)
			if !reflect.DeepEqual(pids, tt.wantPIDs) || listening != tt.wantListening {
				t.Errorf("parseSSListeners(port %q) = %q, %v; want %q, %v", tt.port, pids, listening, tt.wantPIDs, tt.wantListening)
			}
		})
	}
}

func TestParsePIDsOnRealLsofOutput(t *testing.T) {
	want := []string{"423", "424", "425"}
	if got := parsePIDs(readFixture(t, "lsof_t.txt")); !reflect.DeepEqual(got, want) {
		t.Errorf("parsePIDs = %q, want %q", got, want)
	}
}

func TestProcStateOnRealProcStat(t *testing.T) {
	tests := []struct {
		fixture string
		want    byte
	}{
		{"proc_stat_running.txt", 'S'},
		{"proc_stat_zombie.txt", 'Z'},
	}

	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			if got := procState(readFixture(t, tt.fixture)); got != tt.want {
				t.Errorf("procState = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestProcStateOnBrokenInput(t *testing.T) {
	for _, stat := range []string{"", "1234 (no closing bracket S", "1234 (name)"} {
		if got := procState(stat); got != 0 {
			t.Errorf("procState(%q) = %q, want 0", stat, got)
		}
	}
}
