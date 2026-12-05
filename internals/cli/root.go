package cli

import (
	"fmt"
	"os"

	"github.com/ixismail/nukeport/internals/colors"
	"github.com/ixismail/nukeport/internals/nuker"
)

const Version = "1.0.0"

// Exit codes, so scripts can tell what happened
const (
	ExitKilled    = 0 // every process on the port was killed
	ExitFailed    = 1 // a kill or lookup failed, or the OS is unsupported
	ExitUsage     = 2 // the command was used incorrectly
	ExitNotFound  = 3 // nothing is listening on the port
	ExitCancelled = 4 // the user did not confirm the kill
)

func Run(args []string) {

	if len(args) >= 2 && (args[1] == "-h" || args[1] == "--help") {
		printHelp()
		os.Exit(0)
	}

	if len(args) >= 2 && (args[1] == "-v" || args[1] == "--version") {
		fmt.Printf("%sNukeport%s version %s\n", colors.Cyan, colors.Reset, Version)
		os.Exit(0)
	}

	if len(args) < 3 || args[1] != "port" {
		fmt.Printf("%s[ERROR]%s Invalid command.\n", colors.Red, colors.Reset)
		fmt.Printf("Run 'nukeport --help' for usage.\n")
		os.Exit(ExitUsage)
	}

	port := args[2]

	if port == "-h" || port == "--help" {
		printHelp()
		os.Exit(0)
	}

	// Only one port is supported, so don't silently ignore anything after it
	if len(args) > 3 {
		fmt.Printf("%s[ERROR]%s Too many arguments: only one port can be nuked at a time.\n", colors.Red, colors.Reset)
		fmt.Printf("Run 'nukeport --help' for usage.\n")
		os.Exit(ExitUsage)
	}

	fmt.Printf("%s[*]%s Target locked: Port %s\n", colors.Cyan, colors.Reset, port)

	os.Exit(exitCode(nuker.Nuke(port)))
}

// exitCode turns the result of a nuke attempt into the process exit code
func exitCode(result nuker.Result) int {
	switch result {
	case nuker.Killed:
		return ExitKilled
	case nuker.NotFound:
		return ExitNotFound
	case nuker.Cancelled:
		return ExitCancelled
	default:
		return ExitFailed
	}
}
