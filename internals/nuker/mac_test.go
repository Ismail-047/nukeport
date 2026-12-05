package nuker

import (
	"reflect"
	"testing"
)

func TestParsePIDs(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   []string
	}{
		{"single PID", "1234\n", []string{"1234"}},
		{"several PIDs, one per line", "1234\n5678\n91011\n", []string{"1234", "5678", "91011"}},
		{"Windows-style line endings", "1234\r\n5678\r\n", []string{"1234", "5678"}},
		{"duplicates are removed", "1234\n1234\n5678\n", []string{"1234", "5678"}},
		{"stray text is skipped", "lsof: WARNING: can't stat()\n1234\n", []string{"1234"}},
		{"zero and negative numbers are skipped", "0\n-1\n42\n", []string{"42"}},
		{"empty output", "", nil},
		{"whitespace only", " \n\n", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parsePIDs(tt.output); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parsePIDs(%q) = %q, want %q", tt.output, got, tt.want)
			}
		})
	}
}
