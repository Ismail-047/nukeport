package nuker

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/ixismail/nukeport/internals/colors"
)

func NukeWindows(port string) Result {

	// List every active connection with its owning PID using the Windows 'netstat' command.
	// We filter the output ourselves instead of piping it through 'findstr', because
	// 'findstr :80' is a substring match that also hits ports like 8080 and 8000.
	cmd := exec.Command("netstat", "-ano")
	output, err := cmd.Output()

	if err != nil {
		fmt.Printf("%s[ERROR]%s Could not run netstat to look up port %s: %v\n", colors.Red, colors.Reset, port, err)
		return Failed
	}

	pid := findListeningPID(string(output), port)

	if pid == "" {
		return notFound(port)
	}

	if !askForConfirmation(port, pid) {
		return cancelled()
	}

	// Kill the process using Windows 'taskkill'
	killCmd := exec.Command("taskkill", "/F", "/PID", pid)
	killErr := killCmd.Run()

	if killErr != nil {
		fmt.Printf("%s[ERROR]%s Failed to kill PID %s. You might need to run your terminal as Administrator.\n", colors.Red, colors.Reset, pid)
		return Failed
	}

	fmt.Printf("%s[*]%s BOOM! Process %s nuked successfully.\n", colors.Green, colors.Reset, pid)
	return Killed
}

// findListeningPID returns the PID of the process LISTENING on exactly the given port,
// or "" if there is none.
//
// A Windows netstat TCP line looks like:
//
//	TCP    0.0.0.0:8080           0.0.0.0:0              LISTENING       1234
//	TCP    [::]:8080              [::]:0                 LISTENING       1234
//
// so the fields are: protocol, local address, foreign address, state, PID.
func findListeningPID(netstatOutput string, port string) string {
	for _, line := range strings.Split(netstatOutput, "\n") {
		fields := strings.Fields(line)

		// Only TCP lines have a state column, and we only want the process that is actively "LISTENING"
		if len(fields) != 5 || fields[0] != "TCP" || fields[3] != "LISTENING" {
			continue
		}

		// The port is everything after the last ':' in the local address.
		// Using the last ':' also handles IPv6 addresses such as [::]:8080.
		localAddress := fields[1]
		separator := strings.LastIndex(localAddress, ":")
		if separator == -1 {
			continue
		}

		// Compare the whole port number, so 80 never matches 8080 or 8000
		if localAddress[separator+1:] == port {
			return fields[4]
		}
	}

	return ""
}
