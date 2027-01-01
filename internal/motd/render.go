package motd

import (
	"fmt"
	"io"
	"strings"

	"github.com/eterline/deb-motd/internal/config"
	"github.com/eterline/deb-motd/internal/tools"
)

const (
	reset = "\033[0m"
	cyan  = "\033[96m"
	blue  = "\033[94m"
	green = "\033[92m"
	red   = "\033[91m"
	muted = "\033[90m"
	bold  = "\033[1m"
)

type painter struct{ enabled bool }

func (p painter) c(code, s string) string {
	if !p.enabled {
		return s
	}
	return code + s + reset
}

// Render prints a compact dashboard designed for SSH terminals and plain logs.
func Render(cfg *config.DebMotdConfig, w io.Writer, i Info, opts RenderOptions) {
	p := painter{enabled: opts.Color}
	border := "──────────────────────────────────────────────────────────────────────────────"
	fmt.Fprintln(w, p.c(muted, "╭"+border+"╮"))
	row := func(s string) { fmt.Fprintf(w, "│ %-76s │\n", fit(s, 76)) }
	fmt.Fprintln(w, p.c(bold+cyan, "│ "+fit("WELCOME!  /  SYSTEM OVERVIEW", 76)+" │"))
	fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
	row(fmt.Sprintf("%-7s %-25s %-6s %-35s", "HOST", fit(i.Hostname, 25), "OS", fit(i.OS, 35)))
	row(fmt.Sprintf("%-7s %-25s %-6s %-35s", "KERNEL", fit(i.Kernel, 25), "ARCH", fit(i.Architecture, 35)))
	row(fmt.Sprintf("%-7s %-25s %-6s %-35s", "UPTIME", fit(i.Uptime, 25), "INIT", fit(i.InitSystem, 35)))

	if len(cfg.Descriptions) > 0 {
		fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
		for descr, key := range cfg.Descriptions {

			line := fmt.Sprintf("%-10s : %s", fit(strings.TrimSpace(descr), 10),
				fit(tools.ChangeEmptyString(strings.TrimSpace(key), "---"), 65),
			)

			fmt.Fprintln(w, p.c(bold+green, "| "+fit(line, 76)+" │"))

		}
	}

	fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
	row(fmt.Sprintf("%-7s %-6s %-12s %-7s %-6s %-12s", "CPU", fmt.Sprintf("%.1f%%", i.CPUPercent), bar(i.CPUPercent, 12), "LOAD", i.Load, ""))
	memPct := percent(i.MemUsedMB, i.MemTotalMB)
	row(fmt.Sprintf("%-7s %-13s %-12s %-7s %-13s", "MEMORY", fmt.Sprintf("%d/%d MB", i.MemUsedMB, i.MemTotalMB), bar(float64(memPct), 12), "SWAP", fmt.Sprintf("%d/%d MB", i.SwapUsedMB, i.SwapTotalMB)))
	if cfg.Baremetal {
		row(fmt.Sprintf("%-7s %-13s", "TEMP", i.Temperature))
	}
	fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))

	// Network interfaces info info
	row(fmt.Sprintf("%-12s %-7s", "SOCKETS TCP", fmt.Sprint(i.Sockets.TCP)))
	row(fmt.Sprintf("%-12s %-7s", "SOCKETS UDP", fmt.Sprint(i.Sockets.UDP)))
	row(fmt.Sprintf("%-12s %-20s %-11s %-14s", "NETWORK RX", humanBytes(i.RXBytes), "NETWORK TX", humanBytes(i.TXBytes)))
	row(fmt.Sprintf("%-12s %-20s %-39s", "INTERFACE", "MAC", "ADDRESS"))
	for _, iface := range i.NetIfaces {
		row(fmt.Sprintf("%-12s %-20s %-39s", iface.Name, iface.MAC, iface.Addr))
	}

	// User sessions info
	userCount := len(i.Users)
	if userCount > 0 {
		fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
		row(fmt.Sprintf("%-11s %s", "USERS LOGGED", fmt.Sprint(userCount)))
		row(fmt.Sprintf("%-12s %-20s %-39s", "USER", "TERMINAL", "HOST"))
		for _, user := range i.Users {
			row(fmt.Sprintf("%-12s %-20s %-39s", user.Name, user.Terminal, user.Host))
		}
	}

	// Network and Unit services info
	fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
	row(fmt.Sprintf("%-14s %-8s %-16s %-8s %-10s %-8s", "FAILED UNITS", fmt.Sprint(i.FailedUnits), "JOURNAL ERRORS", fmt.Sprint(i.JournalErrors), "UPDATES", fmt.Sprint(i.Updates)))

	// Disks/Storage info
	if len(i.Disks) > 0 {
		fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
		row(fmt.Sprintf("%-14s %-8s %-8s %-8s %-7s %-23s", "FILESYSTEM", "SIZE", "USED", "FREE", "USE", "MOUNT"))
		for _, d := range i.Disks {
			row(fmt.Sprintf("%-14s %-8s %-8s %-8s %-7s %-23s", fit(d.Filesystem, 14), d.Size, d.Used, d.Available, d.Percent, fit(d.Mountpoint, 23)))
		}
	}

	// Docker metadata
	if i.Docker != nil {
		fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
		row(fmt.Sprintf("%-14s %-10s", "DOCKER VER", i.Docker.Version))
		row(fmt.Sprintf("%-14s %-10s", "API VER", i.Docker.APIVersion))
		row(fmt.Sprintf("%-14s %-10s", "KERNEL VER", i.Docker.KernelVersion))
		fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
		row(fmt.Sprintf("%-14s %-10s %-10s %-10s %-7s", "TOTAL", "RUNNING", "PAUSED", "IMAGES", "VOLUMES"))
		row(fmt.Sprintf("%-14d %-10d %-10d %-10d %-7d",
			i.Docker.Containers.Total,
			i.Docker.Containers.Running,
			i.Docker.Containers.Paused,
			i.Docker.Images,
			i.Docker.Volumes,
		))

		fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
		row(fmt.Sprintf("%-45s %-15s %-15s", "NAME", "ID", "STATE"))
		for _, c := range i.Docker.Running {
			row(fmt.Sprintf("%-45s %-15s %-15s", c.Name, c.ID, c.State))
		}
	}

	// Metadata info
	fmt.Fprintln(w, p.c(muted, "├"+border+"┤"))
	row(fmt.Sprintf("%s  %s  %s  %s", "VERSION", i.Version, "GENERATED", i.Date))
	fmt.Fprintln(w, p.c(muted, "╰"+border+"╯"))
	fmt.Fprintf(w, "%s %d ms\n", p.c(muted, "Collection time:"), i.DurationMS)
}

func fit(s string, n int) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), "\r", " ")
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s + strings.Repeat(" ", n-len(r))
}

func percent(a, b uint64) uint64 {
	if b == 0 {
		return 0
	}
	return a * 100 / b
}

func bar(v float64, width int) string {
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	filled := int(v * float64(width) / 100)
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func humanBytes(v uint64) string {
	const mb = 1024 * 1024
	if v >= mb*1024 {
		return fmt.Sprintf("%.1f GiB", float64(v)/(mb*1024))
	}
	return fmt.Sprintf("%.1f MiB", float64(v)/mb)
}
