package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ixismail/nukeport/internal/nuker"
)

func TestPipedHelpHasNoColor(t *testing.T) {
	if os.Getenv("NUKEPORT_TEST_HELP") == "1" {
		Run([]string{"nuke", "--help"})
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestPipedHelpHasNoColor$")
	cmd.Env = append(os.Environ(), "NUKEPORT_TEST_HELP=1", "NO_COLOR=")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if text := string(out); !strings.Contains(text, "USAGE:") || strings.Contains(text, "\x1b[") {
		t.Fatalf("expected plain help on piped stdout, got %q", text)
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr string
	}{
		{"port only", []string{"port", "80"}, options{port: "80"}, ""},
		{"--yes after the port", []string{"port", "80", "--yes"}, options{port: "80", yes: true}, ""},
		{"-y after the port", []string{"port", "80", "-y"}, options{port: "80", yes: true}, ""},
		{"-y before the command", []string{"-y", "port", "80"}, options{port: "80", yes: true}, ""},
		{"-y between command and port", []string{"port", "-y", "80"}, options{port: "80", yes: true}, ""},
		{"help", []string{"--help"}, options{help: true}, ""},
		{"help after the command", []string{"port", "-h"}, options{help: true}, ""},
		{"version", []string{"-v"}, options{version: true}, ""},
		{"no arguments", []string{}, options{}, "Invalid command."},
		{"wrong command", []string{"kill", "80"}, options{}, "Invalid command."},
		{"missing port", []string{"port"}, options{}, "Missing port number."},
		{"missing port with --yes", []string{"port", "--yes"}, options{yes: true}, "Missing port number."},
		{"extra argument", []string{"port", "80", "90"}, options{}, "Too many arguments: only one port can be nuked at a time."},
		{"unknown flag", []string{"port", "80", "--force"}, options{}, "Unknown flag: --force"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(append([]string{"nuke"}, tt.args...))

			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if gotErr != tt.wantErr {
				t.Fatalf("error = %q, want %q", gotErr, tt.wantErr)
			}
			if tt.wantErr == "" && got != tt.want {
				t.Errorf("options = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestExitCode(t *testing.T) {
	tests := []struct {
		result nuker.Result
		want   int
	}{
		{nuker.Killed, ExitKilled},
		{nuker.Failed, ExitFailed},
		{nuker.NotFound, ExitNotFound},
		{nuker.Cancelled, ExitCancelled},
	}

	for _, tt := range tests {
		if got := exitCode(tt.result); got != tt.want {
			t.Errorf("exitCode(%v) = %d, want %d", tt.result, got, tt.want)
		}
	}
}
