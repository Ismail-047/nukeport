package nuker

import (
	"reflect"
	"testing"
)

// Sample 'ss -ltnp' output with ports that share a prefix (80, 8000, 8080), one process
// listening on both IPv4 and IPv6, forked workers, an interface-scoped address,
// and a socket owned by another user (no process column).
const sampleSS = `State  Recv-Q Send-Q Local Address:Port  Peer Address:Port Process
LISTEN 0      511          0.0.0.0:8080       0.0.0.0:*     users:(("node",pid=1234,fd=20))
LISTEN 0      511             [::]:8080          [::]:*     users:(("node",pid=1234,fd=21))
LISTEN 0      128          0.0.0.0:8000       0.0.0.0:*     users:(("gunicorn",pid=2001,fd=5),("gunicorn",pid=2002,fd=5),("gunicorn",pid=2000,fd=5))
LISTEN 0      4096   127.0.0.53%lo:53         0.0.0.0:*     users:(("systemd-resolve",pid=530,fd=14))
LISTEN 0      511             [::1]:3000         [::]:*     users:(("my app",pid=3000,fd=3))
LISTEN 0      128          0.0.0.0:22         0.0.0.0:*
`

func TestParseSSListeners(t *testing.T) {
	tests := []struct {
		name          string
		port          string
		wantPIDs      []string
		wantListening bool
	}{
		{"IPv4 and IPv6 sockets of one process give one PID", "8080", []string{"1234"}, true},
		{"forked workers are all returned", "8000", []string{"2001", "2002", "2000"}, true},
		{"prefix of other ports does not match", "80", nil, false},
		{"suffix of another port does not match", "000", nil, false},
		{"interface-scoped address", "53", []string{"530"}, true},
		{"IPv6 loopback, process name with a space", "3000", []string{"3000"}, true},
		{"listener owned by another user", "22", nil, true},
		{"port with no listener", "9999", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pids, listening := parseSSListeners(sampleSS, tt.port)
			if !reflect.DeepEqual(pids, tt.wantPIDs) || listening != tt.wantListening {
				t.Errorf("parseSSListeners(port %q) = %q, %v; want %q, %v", tt.port, pids, listening, tt.wantPIDs, tt.wantListening)
			}
		})
	}
}
