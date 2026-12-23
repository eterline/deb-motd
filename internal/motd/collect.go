package motd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Collect gathers host metrics using Linux procfs/sysfs and available system tools.
func Collect(ctx context.Context) Info {
	started := time.Now()
	i := Info{Version: "dev", Date: time.Now().Format("2006-01-02 15:04:05 MST"), Architecture: runtime.GOARCH}
	i.Hostname, _ = os.Hostname()
	i.MachineID = readFirst("/etc/machine-id", "/var/lib/dbus/machine-id")
	if i.MachineID == "" {
		i.MachineID = "unavailable"
	}
	i.OS = prettyOS()
	i.Kernel = readFirst("/proc/sys/kernel/osrelease")
	i.Uptime = uptime()
	i.Load = loadAverage()
	i.CPUPercent = cpuUsage()
	i.MemTotalMB, i.MemUsedMB = memory()
	i.SwapTotalMB, i.SwapUsedMB = swap()
	i.Temperature = temperature()
	i.RXBytes, i.TXBytes = networkTraffic()
	i.Sockets = socketCount()
	i.Users = loggedUsers(ctx)
	i.Disks = diskUsage(ctx)
	i.InitSystem = detectInit()
	i.FailedUnits, i.JournalErrors = serviceHealth(ctx, i.InitSystem)
	i.Updates, i.UpdateSource = availableUpdates(ctx)
	i.DurationMS = time.Since(started).Milliseconds()
	return i
}

func readFirst(paths ...string) string {
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err == nil {
			if s := strings.TrimSpace(string(b)); s != "" {
				return s
			}
		}
	}
	return ""
}

func prettyOS() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Linux"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			v := strings.TrimPrefix(line, "PRETTY_NAME=")
			v = strings.Trim(v, "\"'")
			return v
		}
	}
	return "Linux"
}

func uptime() string {
	fields := strings.Fields(readFirst("/proc/uptime"))
	if len(fields) == 0 {
		return "N/A"
	}
	f, _ := strconv.ParseFloat(fields[0], 64)
	s := uint64(f)
	d, h, m := s/86400, (s%86400)/3600, (s%3600)/60
	if d > 0 {
		return fmt.Sprintf("%dd %dh %dm", d, h, m)
	}
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}

func loadAverage() string {
	f := strings.Fields(readFirst("/proc/loadavg"))
	if len(f) < 3 {
		return "N/A"
	}
	return strings.Join(f[:3], " ")
}

func cpuCounters() (total, idle uint64) {
	f := strings.Fields(strings.SplitN(readFirst("/proc/stat"), "\n", 2)[0])
	if len(f) < 5 {
		return
	}
	for n, s := range f[1:] {
		v, _ := strconv.ParseUint(s, 10, 64)
		total += v
		if n == 3 || n == 4 {
			idle += v
		}
	}
	return
}

func cpuUsage() float64 {
	t1, i1 := cpuCounters()
	time.Sleep(100 * time.Millisecond)
	t2, i2 := cpuCounters()
	if t2 <= t1 || i2 < i1 {
		return 0
	}
	dt, di := t2-t1, i2-i1
	if dt == 0 {
		return 0
	}
	return 100 * float64(dt-di) / float64(dt)
}

func parseMeminfo() map[string]uint64 {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return nil
	}
	defer f.Close()
	values := make(map[string]uint64)
	s := bufio.NewScanner(f)
	for s.Scan() {
		p := strings.Fields(s.Text())
		if len(p) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(p[1], 10, 64)
		values[strings.TrimSuffix(p[0], ":")] = v
	}
	return values
}

func memory() (total, used uint64) {
	m := parseMeminfo()
	total = m["MemTotal"]
	available := m["MemAvailable"]
	if available == 0 {
		available = m["MemFree"] + m["Buffers"] + m["Cached"] + m["SReclaimable"] - m["Shmem"]
	}
	if total >= available {
		used = total - available
	}
	return total / 1024, used / 1024
}

func swap() (total, used uint64) {
	m := parseMeminfo()
	total, free := m["SwapTotal"], m["SwapFree"]
	if total >= free {
		used = total - free
	}
	return total / 1024, used / 1024
}

func temperature() string {
	paths, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	paths2, _ := filepath.Glob("/sys/class/hwmon/hwmon*/temp*_input")
	paths = append(paths, paths2...)
	for _, p := range paths {
		v, err := strconv.ParseInt(strings.TrimSpace(readFirst(p)), 10, 64)
		if err == nil && v > 0 {
			if v > 1000 {
				v /= 1000
			}
			return fmt.Sprintf("%d°C", v)
		}
	}
	return "N/A"
}

func networkTraffic() (rx, tx uint64) {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		p := strings.SplitN(s.Text(), ":", 2)
		if len(p) != 2 || strings.TrimSpace(p[0]) == "lo" {
			continue
		}
		v := strings.Fields(p[1])
		if len(v) < 9 {
			continue
		}
		a, _ := strconv.ParseUint(v[0], 10, 64)
		b, _ := strconv.ParseUint(v[8], 10, 64)
		rx += a
		tx += b
	}
	return
}

func socketCount() int {
	count := 0
	for _, p := range []string{"/proc/net/tcp", "/proc/net/tcp6", "/proc/net/udp", "/proc/net/udp6"} {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(lines) > 1 {
			count += len(lines) - 1
		}
	}
	return count
}

func loggedUsers(ctx context.Context) int {
	out, err := exec.CommandContext(ctx, "who").Output()
	if err != nil {
		return 0
	}
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

func diskUsage(ctx context.Context) []Disk {
	out, err := exec.CommandContext(ctx, "df", "-hP", "-x", "tmpfs", "-x", "devtmpfs", "-x", "squashfs").Output()
	if err != nil {
		return nil
	}
	var disks []Disk
	for n, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if n == 0 {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 6 {
			continue
		}
		disks = append(disks, Disk{Filesystem: f[0], Size: f[1], Used: f[2], Available: f[3], Percent: f[4], Mountpoint: strings.Join(f[5:], " ")})
	}
	return disks
}
