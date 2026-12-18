// Example tool showing the Arsenal runtime API from Go.
//
// Variables use this org's ARSENAL_EXAMPLE_ prefix (branding.env_prefix). Tools
// must use their own org's prefix, because the runner sets <PREFIX>_* variables.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func runCmd(args ...string) string {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.Output()
	if err != nil {
		return "<unavailable>"
	}
	return strings.TrimSpace(string(out))
}

func main() {
	fmt.Println("=== Example Go Tool ===")
	fmt.Println()

	hostname, _ := os.Hostname()
	fmt.Println("System Info:")
	fmt.Printf("  Hostname: %s\n", hostname)
	fmt.Printf("  OS:       %s\n", runtime.GOOS)
	fmt.Printf("  Arch:     %s\n", runtime.GOARCH)
	fmt.Println()

	fmt.Println("Runtime Environment:")
	envVars := []string{
		"ARSENAL_EXAMPLE_TOOL_NAME",
		"ARSENAL_EXAMPLE_TOOL_VERSION",
		"ARSENAL_EXAMPLE_INSTALL_ROOT",
		"ARSENAL_EXAMPLE_LOG_DIR",
		"ARSENAL_EXAMPLE_RUNTIME_API",
	}
	for _, v := range envVars {
		val := os.Getenv(v)
		if val == "" {
			val = "<not set>"
		}
		fmt.Printf("  %s: %s\n", v, val)
	}
	fmt.Println()

	fmt.Println("Runtime API:")

	// The entrypoint sets <PREFIX>_BIN so tools can call runtime API subcommands
	// back through it.
	cliBin := os.Getenv("ARSENAL_EXAMPLE_BIN")
	if cliBin == "" {
		cliBin = "arsenal-example"
	}

	plat := runCmd(cliBin, "runtime", "env", "platform")
	arch := runCmd(cliBin, "runtime", "env", "arch")
	fmt.Printf("  Platform: %s\n", plat)
	fmt.Printf("  Arch:     %s\n", arch)

	runCmd(cliBin, "runtime", "log", "info", "Example Go tool executed")

	regRepo := runCmd(cliBin, "runtime", "config", "get", "registry.repo")
	fmt.Printf("  Registry: %s\n", regRepo)

	fmt.Println()
	fmt.Printf("Arguments passed: %s\n", strings.Join(os.Args[1:], " "))
	fmt.Println()
	fmt.Println("Done.")
}
