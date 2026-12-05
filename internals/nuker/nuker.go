package nuker

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/ixismail/nukeport/internals/colors"
)

// Result tells the caller how a nuke attempt ended, so the CLI can turn it into an exit code
type Result int

const (
	// Killed means every process listening on the port was killed
	Killed Result = iota
	// Failed means something went wrong: a kill failed, a lookup tool is missing, the owner is hidden, or the OS is unsupported
	Failed
	// NotFound means nothing is listening on the port
	NotFound
	// Cancelled means the user did not confirm the kill
	Cancelled
)

// Nuke stops whatever is listening on port. With assumeYes it doesn't ask for confirmation,
// so it can run in scripts.
func Nuke(port string, assumeYes bool) Result {
	osType := runtime.GOOS

	switch osType {
	case "windows":
		fmt.Printf("%s[*]%s OS Detected: 💻 Windows\n", colors.Cyan, colors.Reset)
		return NukeWindows(port, assumeYes)
	case "darwin":
		fmt.Printf("%s[*]%s OS Detected: 🍎 macOS\n", colors.Cyan, colors.Reset)
		return NukeMac(port, assumeYes)
	case "linux":
		fmt.Printf("%s[*]%s OS Detected: 🐧 Linux\n", colors.Cyan, colors.Reset)
		return NukeLinux(port, assumeYes)
	default:
		fmt.Printf("%s[ERROR]%s Unsupported OS -> %s\n", colors.Red, colors.Reset, osType)
		return Failed
	}
}

// askForConfirmation asks before killing. The default is No: only "y" or "yes" confirms,
// and pressing Enter (or closed input, as in a script) cancels.
// With assumeYes (the --yes flag) it only reports what it found and confirms without asking.
func askForConfirmation(port string, pid string, assumeYes bool) bool {

	if assumeYes {
		fmt.Printf("%s[*]%s Found Process ID %s holding port %s. Stopping it (--yes).\n", colors.Yellow, colors.Reset, pid, port)
		return true
	}

	fmt.Printf("%s[?]%s Found Process ID %s holding port %s. Kill it? [y/N]: ", colors.Yellow, colors.Reset, pid, port)

	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))

	return answer == "y" || answer == "yes"
}

// cancelled prints the cancel message and returns the Cancelled result
func cancelled() Result {
	fmt.Printf("%s[*]%s Operation cancelled by user.\n", colors.Cyan, colors.Reset)
	return Cancelled
}

// notFound prints the "nothing listening" message and returns the NotFound result
func notFound(port string) Result {
	fmt.Printf("%s[*]%s No listening process found on port %s.\n", colors.Cyan, colors.Reset, port)
	return NotFound
}
