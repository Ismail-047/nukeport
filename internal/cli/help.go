package cli

import (
	"fmt"

	"github.com/ixismail/nukeport/internal/colors"
)

func printHelp() {
	fmt.Println(" ")
	fmt.Printf("%sNukeport%s - Fast and cross-platform port killer\n\n", colors.Cyan, colors.Reset)
	fmt.Printf("%sUSAGE:%s\n", colors.Yellow, colors.Reset)
	fmt.Printf("  nuke port <port> [--yes]\n")
	fmt.Printf("  nuke --help | --version\n\n")
	fmt.Printf("%sFLAGS:%s\n", colors.Yellow, colors.Reset)
	fmt.Printf("  -y, --yes      Don't ask for confirmation (for scripts)\n")
	fmt.Printf("  -h, --help     Show help information\n")
	fmt.Printf("  -v, --version  Show current version\n\n")
	fmt.Printf("%sEXAMPLES:%s\n", colors.Yellow, colors.Reset)
	fmt.Printf("  nuke port 8080\n")
	fmt.Printf("  nuke port 8080 --yes\n\n")
	fmt.Printf("%sEXIT CODES:%s\n", colors.Yellow, colors.Reset)
	fmt.Printf("  0  Process killed\n")
	fmt.Printf("  1  Kill or lookup failed\n")
	fmt.Printf("  2  Invalid command\n")
	fmt.Printf("  3  Nothing listening on the port\n")
	fmt.Printf("  4  Cancelled at the prompt\n")
	fmt.Println(" ")
}
