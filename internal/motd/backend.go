package motd

import (
	"context"
	"os"
	"os/exec"
	"strings"
)

func fileExists(path string) bool { _, err := os.Stat(path); return err == nil }

// detectInit identifies the active service manager without assuming a distro default.
func detectInit() string {
	marker := strings.TrimSpace(readFirst("/usr/share/deb-motd/backend"))
	if marker == "systemd" || fileExists("/usr/share/deb-motd/backend.d/systemd") {
		return "systemd"
	}
	if marker == "openrc" || fileExists("/usr/share/deb-motd/backend.d/openrc") {
		return "OpenRC"
	}
	if _, err := os.Stat("/run/openrc/softlevel"); err == nil {
		return "OpenRC"
	}
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		return "systemd"
	}
	if _, err := exec.LookPath("rc-status"); err == nil {
		return "OpenRC"
	}
	if _, err := exec.LookPath("systemctl"); err == nil {
		return "systemd"
	}
	return "unknown"
}

func serviceHealth(ctx context.Context, manager string) (failed, errors int) {
	switch manager {
	case "systemd":
		out, err := exec.CommandContext(ctx, "systemctl", "--failed", "--no-legend", "--no-pager").Output()
		if err == nil {
			for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				if strings.TrimSpace(line) != "" {
					failed++
				}
			}
		}
		out, err = exec.CommandContext(ctx, "journalctl", "-p", "err", "-b", "--no-pager", "-q", "-n", "1000").Output()
		if err == nil {
			for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				if strings.TrimSpace(line) != "" {
					errors++
				}
			}
		}
	case "OpenRC":
		out, err := exec.CommandContext(ctx, "rc-status", "--all").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				l := strings.ToLower(line)
				if strings.Contains(l, "[ crashed ]") || strings.Contains(l, "[  crashed  ]") {
					failed++
				}
			}
		}
	}
	return
}
