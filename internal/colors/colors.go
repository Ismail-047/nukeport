package colors

import "os"

// ANSI color codes for terminal output. They are empty in plain-output mode.
var (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Cyan   = "\033[36m"
	Yellow = "\033[33m"
	Green  = "\033[32m"
	Gray   = "\033[90m"
)

func init() {
	info, err := os.Stdout.Stat()
	if os.Getenv("NO_COLOR") != "" || err != nil || info.Mode()&os.ModeCharDevice == 0 {
		Reset, Red, Cyan, Yellow, Green, Gray = "", "", "", "", "", ""
	}
}
