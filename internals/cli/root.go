package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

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

	opts, err := parseArgs(args)

	if opts.help {
		printHelp()
		os.Exit(0)
	}

	if opts.version {
		fmt.Printf("%sNukeport%s version %s\n", colors.Cyan, colors.Reset, Version)
		os.Exit(0)
	}

	if err != nil {
		fmt.Printf("%s[ERROR]%s %v\n", colors.Red, colors.Reset, err)
		fmt.Printf("Run 'nukeport --help' for usage.\n")
		os.Exit(ExitUsage)
	}

	fmt.Printf("%s[*]%s Target locked: Port %s\n", colors.Cyan, colors.Reset, opts.port)

	os.Exit(exitCode(nuker.Nuke(opts.port, opts.yes)))
}

// options is what the user asked for on the command line
type options struct {
	help    bool
	version bool
	yes     bool // skip the confirmation prompt
	port    string
}

// parseArgs reads the command line (args[0] is the program name).
// Flags may appear anywhere, so both 'nukeport -y port 80' and 'nukeport port 80 --yes' work.
// The rest must be exactly: port <number>.
func parseArgs(args []string) (options, error) {
	var opts options
	var positional []string
	var unknownFlag string

	for _, arg := range args[1:] {
		switch arg {
		case "-h", "--help":
			opts.help = true
		case "-v", "--version":
			opts.version = true
		case "-y", "--yes":
			opts.yes = true
		default:
			if strings.HasPrefix(arg, "-") && unknownFlag == "" {
				unknownFlag = arg
				continue
			}
			positional = append(positional, arg)
		}
	}

	// --help and --version win over everything else, as before
	if opts.help || opts.version {
		return opts, nil
	}

	switch {
	case unknownFlag != "":
		return opts, fmt.Errorf("Unknown flag: %s", unknownFlag)
	case len(positional) == 0 || positional[0] != "port":
		return opts, errors.New("Invalid command.")
	case len(positional) == 1:
		return opts, errors.New("Missing port number.")
	case len(positional) > 2:
		// Only one port is supported, so don't silently ignore anything after it
		return opts, errors.New("Too many arguments: only one port can be nuked at a time.")
	}

	opts.port = positional[1]
	return opts, nil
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
