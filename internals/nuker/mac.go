package nuker

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/ixismail/nukeport/internals/colors"
)

func NukeMac(port string) {

	// Search for the port using 'lsof'
	// -i tcp:<port> targets the specific port
	// -sTCP:LISTEN ensures we only grab the background service, not a random active connection
	// -t strips all formatting and returns ONLY the Process IDs, one per line
	cmd := exec.Command("lsof", "-i", fmt.Sprintf("tcp:%s", port), "-sTCP:LISTEN", "-t")

	// Read only standard output, so warnings lsof prints on standard error
	// never get mixed into the Process IDs. lsof exits with 1 when nothing matches,
	// so we decide based on what it printed rather than on the error.
	output, _ := cmd.Output()
	pids := parsePIDs(string(output))

	if len(pids) == 0 {
		fmt.Printf("%s[*]%s No listening process found on port %s.\n", colors.Cyan, colors.Reset, port)
		return
	}

	// Several processes can listen on the same port (for example a server and its forked workers),
	// so ask once for all of them
	if !askForConfirmation(port, strings.Join(pids, ", ")) {
		fmt.Printf("%s[*]%s Operation cancelled by user.\n", colors.Cyan, colors.Reset)
		return
	}

	killPIDs(pids)
}

// killPIDs sends 'kill -9' to each process on its own (used on macOS and Linux),
// so one failure doesn't stop the others from being killed.
func killPIDs(pids []string) {
	for _, pid := range pids {
		killCmd := exec.Command("kill", "-9", pid)
		killErr := killCmd.Run()

		if killErr != nil {
			fmt.Printf("%s[ERROR]%s Failed to kill PID %s. You may need sudo permissions.\n", colors.Red, colors.Reset, pid)
			continue
		}

		fmt.Printf("%s[*]%s BOOM! Process %s nuked successfully.\n", colors.Green, colors.Reset, pid)
	}
}

// parsePIDs turns 'lsof -t' output (one Process ID per line) into a list of unique PIDs.
// Anything that isn't a positive whole number is skipped.
func parsePIDs(output string) []string {
	var pids []string
	seen := make(map[string]bool)

	for _, field := range strings.Fields(output) {
		n, err := strconv.Atoi(field)
		if err != nil || n <= 0 || seen[field] {
			continue
		}
		seen[field] = true
		pids = append(pids, field)
	}

	return pids
}
