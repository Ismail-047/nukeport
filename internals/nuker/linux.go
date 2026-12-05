package nuker

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/ixismail/nukeport/internals/colors"
)

func NukeLinux(port string) {

	// Look up only the processes LISTENING on the port. We don't use 'fuser' here,
	// because it returns every process using the port, including clients connected to it.
	pids, listening, err := findLinuxListeners(port)

	if err != nil {
		fmt.Printf("%s[ERROR]%s %v\n", colors.Red, colors.Reset, err)
		return
	}

	if len(pids) == 0 {
		if listening {
			// ss can see the socket but hides the owner when we aren't allowed to inspect that process
			if os.Geteuid() == 0 {
				// Even root can be blocked, for example inside a container without the SYS_PTRACE capability
				fmt.Printf("%s[ERROR]%s Something is listening on port %s, but the system won't reveal which process owns it.\n", colors.Red, colors.Reset, port)
			} else {
				fmt.Printf("%s[ERROR]%s Something is listening on port %s, but it belongs to another user. Try again with sudo.\n", colors.Red, colors.Reset, port)
			}
			return
		}
		fmt.Printf("%s[*]%s No listening process found on port %s.\n", colors.Cyan, colors.Reset, port)
		return
	}

	if !askForConfirmation(port, strings.Join(pids, ", ")) {
		fmt.Printf("%s[*]%s Operation cancelled by user.\n", colors.Cyan, colors.Reset)
		return
	}

	killPIDs(pids)
}

// findLinuxListeners returns the PIDs listening on the given TCP port.
// listening is true when a listening socket exists on the port, even if its owner is hidden from us.
func findLinuxListeners(port string) (pids []string, listening bool, err error) {

	// 'ss' ships with iproute2 on almost every modern distro.
	// -l listening sockets only, -t TCP only, -n numeric ports, -p show the owning processes
	output, ssErr := exec.Command("ss", "-ltnp").Output()
	if ssErr == nil {
		pids, listening = parseSSListeners(string(output), port)
		return pids, listening, nil
	}

	// Fall back to 'lsof' on systems without 'ss' (for example some minimal containers).
	// Read only standard output, so warnings never get mixed into the PIDs.
	// lsof exits with 1 when nothing matches, so we decide based on what it printed.
	output, lsofErr := exec.Command("lsof", "-i", fmt.Sprintf("tcp:%s", port), "-sTCP:LISTEN", "-t").Output()
	if errors.Is(lsofErr, exec.ErrNotFound) {
		return nil, false, errors.New("nukeport needs either 'ss' (iproute2) or 'lsof' installed to find processes on Linux")
	}

	pids = parsePIDs(string(output))
	return pids, len(pids) > 0, nil
}

// ssPIDPattern matches the pid=<number> entries in the process column of 'ss -p'
var ssPIDPattern = regexp.MustCompile(`pid=(\d+)`)

// parseSSListeners reads 'ss -ltnp' output and returns the unique PIDs listening on exactly the given port.
//
// An 'ss -ltnp' line looks like:
//
//	LISTEN 0  4096  0.0.0.0:8080  0.0.0.0:*  users:(("node",pid=1234,fd=20),("node",pid=1235,fd=20))
//	LISTEN 0  4096     [::]:8080     [::]:*  users:(("node",pid=1234,fd=21))
//
// so the fields are: state, receive queue, send queue, local address, peer address, process.
// The process column is missing when the socket belongs to another user and we are not root.
func parseSSListeners(ssOutput string, port string) (pids []string, listening bool) {
	seen := make(map[string]bool)

	for _, line := range strings.Split(ssOutput, "\n") {
		fields := strings.Fields(line)

		// Skips the header line and anything that isn't a listening socket
		if len(fields) < 5 || fields[0] != "LISTEN" {
			continue
		}

		// The port is everything after the last ':' in the local address.
		// Using the last ':' also handles IPv6 addresses such as [::]:8080.
		localAddress := fields[3]
		separator := strings.LastIndex(localAddress, ":")
		if separator == -1 || localAddress[separator+1:] != port {
			continue
		}

		listening = true

		// A process can hold several sockets on the same port (IPv4 and IPv6, or forked workers),
		// so collect every pid and drop the duplicates
		processColumn := strings.Join(fields[5:], " ")
		for _, match := range ssPIDPattern.FindAllStringSubmatch(processColumn, -1) {
			pid := match[1]
			if !seen[pid] {
				seen[pid] = true
				pids = append(pids, pid)
			}
		}
	}

	return pids, listening
}
