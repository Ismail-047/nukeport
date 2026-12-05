package nuker

import "testing"

// Sample 'netstat -ano' output with ports that share a prefix (80, 8000, 8080),
// an IPv6 listener, an established connection and a UDP line.
const sampleNetstat = `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:135            0.0.0.0:0              LISTENING       1824
  TCP    0.0.0.0:8000           0.0.0.0:0              LISTENING       2000
  TCP    127.0.0.1:8080         0.0.0.0:0              LISTENING       8080
  TCP    127.0.0.1:52100        127.0.0.1:80           ESTABLISHED     5210
  TCP    [::]:3000              [::]:0                 LISTENING       3000
  UDP    0.0.0.0:80             *:*                                    9999
`

func TestFindListeningPID(t *testing.T) {
	tests := []struct {
		name string
		port string
		want string
	}{
		{"exact IPv4 match", "8080", "8080"},
		{"exact match among shared prefixes", "8000", "2000"},
		{"prefix of other ports does not match", "80", ""},
		{"suffix of another port does not match", "35", ""},
		{"IPv6 listener", "3000", "3000"},
		{"foreign address port is ignored", "52100", ""},
		{"port with no listener", "9999", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findListeningPID(sampleNetstat, tt.port); got != tt.want {
				t.Errorf("findListeningPID(port %q) = %q, want %q", tt.port, got, tt.want)
			}
		})
	}
}
