package motd

import (
	"context"
	"os/exec"
	"strings"
)

// availableUpdates queries the native package manager and returns a best-effort count.
func availableUpdates(ctx context.Context) (int, string) {
	if _, err := exec.LookPath("apt-get"); err == nil {
		out, err := exec.CommandContext(ctx, "apt", "list", "--upgradable").Output()
		if err != nil {
			return 0, "APT unavailable"
		}
		return countLines(string(out), "Listing..."), "APT"
	}
	if _, err := exec.LookPath("pacman"); err == nil {
		out, err := exec.CommandContext(ctx, "pacman", "-Qu").Output()
		if err != nil && len(out) == 0 {
			return 0, "Pacman unavailable"
		}
		return countLines(string(out)), "Pacman"
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		out, _ := exec.CommandContext(ctx, "dnf", "-q", "check-update").CombinedOutput()
		return countDNF(string(out)), "DNF"
	}
	if _, err := exec.LookPath("yum"); err == nil {
		out, _ := exec.CommandContext(ctx, "yum", "-q", "check-update").CombinedOutput()
		return countDNF(string(out)), "YUM"
	}
	return 0, "not detected"
}

func countLines(output string, ignored ...string) int {
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		skip := false
		for _, prefix := range ignored {
			if strings.HasPrefix(line, prefix) {
				skip = true
				break
			}
		}
		if !skip {
			count++
		}
	}
	return count
}

func countDNF(output string) int {
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		f := strings.Fields(line)
		if len(f) >= 3 && !strings.HasPrefix(f[0], "Last metadata") && !strings.HasPrefix(f[0], "Obsoleting") {
			count++
		}
	}
	return count
}
