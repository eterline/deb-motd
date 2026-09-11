package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var Version = "dev"

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Cyan   = "\033[36m"
	White  = "\033[97m"
)

type SystemInfo struct {
	MotdDurationMs int64

	HostUUID string
	Hostname string
	Kernel   string
	OS       string
	Uptime   string
	Date     string

	Load      string
	CPUUsage  float64
	MemTotal  uint64
	MemUsed   uint64
	SwapTotal uint64
	SwapUsed  uint64
	Temp      string

	RX uint64
	TX uint64

	Sockets int

	FailedUnits  int
	JournalError int
	Updates      int
	Users        int

	Disks string
}

func main() {
	var wg sync.WaitGroup

	var (
		info SystemInfo
		mu   sync.Mutex
	)

	startAt := time.Now()

	info.HostUUID = hostUUID()
	info.Hostname, _ = os.Hostname()
	info.Kernel = kernelVersion()
	info.OS = prettyOS()
	info.Uptime = uptime()
	info.Date = time.Now().Format("Mon Jan 02 15:04:05 MST 2006")

	info.Load = loadAverage()
	info.CPUUsage = cpuUsage()

	info.MemTotal, info.MemUsed = memory()
	info.SwapTotal, info.SwapUsed = swap()
	info.Temp = temperature()

	info.RX, info.TX = networkTraffic()
	info.Sockets = socketCount()
	info.Users = loggedUsers()
	info.Disks = diskUsage()

	wg.Go(func() {
		v := failedSystemdUnits()

		mu.Lock()
		info.FailedUnits = v
		mu.Unlock()
	})

	wg.Go(func() {
		v := failedSystemdUnits()

		mu.Lock()
		info.FailedUnits = v
		mu.Unlock()
	})

	wg.Go(func() {
		v := journalErrors()

		mu.Lock()
		info.JournalError = v
		mu.Unlock()
	})

	wg.Go(func() {
		v := availableUpdates()

		mu.Lock()
		info.Updates = v
		mu.Unlock()
	})

	wg.Wait()
	info.MotdDurationMs = time.Since(startAt).Milliseconds()

	printMOTD(info)
}

func kernelVersion() string {
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return runtime.GOOS
	}

	return strings.TrimSpace(string(data))
}

func prettyOS() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Linux"
	}

	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
		}
	}

	return "Linux"
}

func uptime() string {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return "N/A"
	}

	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return "N/A"
	}

	secondsFloat, _ := strconv.ParseFloat(fields[0], 64)
	seconds := uint64(secondsFloat)

	days := seconds / 86400
	seconds %= 86400

	hours := seconds / 3600
	seconds %= 3600

	minutes := seconds / 60

	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, minutes)
	default:
		return fmt.Sprintf("%dm", minutes)
	}
}

func loadAverage() string {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return "N/A"
	}

	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return "N/A"
	}

	return strings.Join(fields[:3], " ")
}

func cpuUsage() float64 {
	readCPU := func() (uint64, uint64) {
		data, err := os.ReadFile("/proc/stat")
		if err != nil {
			return 0, 0
		}

		line := strings.SplitN(string(data), "\n", 2)[0]
		fields := strings.Fields(line)

		if len(fields) < 5 {
			return 0, 0
		}

		var values []uint64
		for _, f := range fields[1:] {
			v, _ := strconv.ParseUint(f, 10, 64)
			values = append(values, v)
		}

		var total uint64
		for _, v := range values {
			total += v
		}

		idle := values[3]
		if len(values) > 4 {
			idle += values[4] // iowait
		}

		return total, idle
	}

	total1, idle1 := readCPU()

	// Маленький интервал для получения текущей загрузки.
	time.Sleep(100 * time.Millisecond)

	total2, idle2 := readCPU()

	totalDelta := total2 - total1
	idleDelta := idle2 - idle1

	if totalDelta == 0 {
		return 0
	}

	return 100 * float64(totalDelta-idleDelta) / float64(totalDelta)
}

func memory() (total, used uint64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return
	}

	var memFree, buffers, cached, sreclaimable, shmem uint64

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		value, _ := strconv.ParseUint(fields[1], 10, 64)

		switch fields[0] {
		case "MemTotal:":
			total = value
		case "MemFree:":
			memFree = value
		case "Buffers:":
			buffers = value
		case "Cached:":
			cached = value
		case "SReclaimable:":
			sreclaimable = value
		case "Shmem:":
			shmem = value
		}
	}

	// Аналогично современному free:
	available := memFree + buffers + cached + sreclaimable
	if available > shmem {
		available -= shmem
	}

	used = total - available

	// /proc/meminfo в kB -> MB
	total /= 1024
	used /= 1024

	return
}

func swap() (total, used uint64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return
	}

	var free uint64

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		value, _ := strconv.ParseUint(fields[1], 10, 64)

		switch fields[0] {
		case "SwapTotal:":
			total = value
		case "SwapFree:":
			free = value
		}
	}

	total /= 1024
	free /= 1024

	if total >= free {
		used = total - free
	}

	return
}

func temperature() string {
	// Сначала thermal_zone, потому что это не требует sensors.
	matches, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")

	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		value, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
		if err != nil {
			continue
		}

		if value > 1000 {
			return fmt.Sprintf("%d°C", value/1000)
		}
	}

	// Fallback: hwmon.
	matches, _ = filepath.Glob("/sys/class/hwmon/hwmon*/temp*_input")

	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		value, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
		if err != nil {
			continue
		}

		if value > 1000 {
			return fmt.Sprintf("%d°C", value/1000)
		}
	}

	return "N/A"
}

func networkTraffic() (rx, tx uint64) {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if !strings.Contains(line, ":") {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		iface := strings.TrimSpace(parts[0])

		// loopback обычно неинтересен для MOTD.
		if iface == "lo" {
			continue
		}

		fields := strings.Fields(parts[1])
		if len(fields) < 9 {
			continue
		}

		rxBytes, _ := strconv.ParseUint(fields[0], 10, 64)
		txBytes, _ := strconv.ParseUint(fields[8], 10, 64)

		rx += rxBytes
		tx += txBytes
	}

	return
}

func socketCount() int {
	data, err := os.ReadFile("/proc/net/tcp")
	if err != nil {
		return 0
	}

	// tcp + tcp6 + udp + udp6.
	count := 0

	for _, path := range []string{
		"/proc/net/tcp",
		"/proc/net/tcp6",
		"/proc/net/udp",
		"/proc/net/udp6",
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		lines := bytes.Count(data, []byte{'\n'})
		if lines > 0 {
			count += lines - 1
		}
	}

	_ = data

	return count
}

func loggedUsers() int {
	file, err := os.Open("/var/run/utmp")
	if err != nil {
		return 0
	}
	defer file.Close()

	const recordSize = 384
	const userProcess = 7

	buf := make([]byte, recordSize)
	count := 0

	for {
		n, err := file.Read(buf)
		if n != recordSize {
			break
		}

		if err != nil {
			break
		}

		utType := uint16(buf[0]) | uint16(buf[1])<<8
		if utType == userProcess {
			count++
		}
	}

	return count
}

func diskUsage() string {
	cmd := exec.Command(
		"df",
		"-h",
		"--output=source,size,used,avail,pcent,target",
		"-x", "tmpfs",
		"-x", "devtmpfs",
	)

	out, err := cmd.Output()
	if err != nil {
		return "N/A"
	}

	return strings.TrimSpace(string(out))
}

func failedSystemdUnits() int {
	cmd := exec.Command(
		"systemctl",
		"--failed",
		"--no-legend",
		"--no-pager",
	)

	out, err := cmd.Output()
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

func journalErrors() int {
	cmd := exec.Command(
		"journalctl",
		"-p", "err",
		"-b",
		"--no-pager",
		"-q",
	)

	out, err := cmd.Output()
	if err != nil {
		return 0
	}

	if len(bytes.TrimSpace(out)) == 0 {
		return 0
	}

	return bytes.Count(out, []byte{'\n'})
}

func availableUpdates() int {
	if _, err := os.Stat("/usr/bin/apt"); err != nil {
		return 0
	}

	cmd := exec.Command(
		"apt",
		"list",
		"--upgradable",
	)

	out, err := cmd.Output()
	if err != nil {
		return 0
	}

	count := 0

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)

		if line == "" ||
			strings.HasPrefix(line, "Listing...") {
			continue
		}

		count++
	}

	return count
}

func hostUUID() string {
	paths := []string{
		"/var/lib/dbus/machine-id",
		"/etc/machine-id",
	}

	for _, path := range paths {
		idRaw, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		id := strings.TrimSpace(string(idRaw))
		if id == "" {
			continue
		}

		id = normalizeUUID(id)
		if id != "" {
			return id
		}
	}

	return "<NULL>"
}

func normalizeUUID(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))

	id = strings.ReplaceAll(id, "-", "")
	id = strings.ReplaceAll(id, "{", "")
	id = strings.ReplaceAll(id, "}", "")

	if len(id) != 32 {
		return ""
	}

	for _, c := range id {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return ""
		}
	}

	// xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	return fmt.Sprintf(
		"%s-%s-%s-%s-%s",
		id[0:8],
		id[8:12],
		id[12:16],
		id[16:20],
		id[20:32],
	)
}

func printMOTD(i SystemInfo) {
	fmt.Printf("MOTD Version: %s\n\n", Version)
	fmt.Printf("%s", Cyan)
	fmt.Println("===============================================================")
	fmt.Println("           System Status")
	fmt.Println("===============================================================")
	fmt.Printf("%s", Reset)

	fmt.Printf(
		"%sHost:%s %-20s\n"+
			"%sMachineID:%s %s\n"+
			"%sDate:%s %s\n"+
			"%sOS:%s %-22s\n"+
			"%sKernel:%s %s\n"+
			"%sUptime:%s %s\n",
		White, Reset, i.Hostname,
		White, Reset, i.HostUUID,
		White, Reset, i.Date,
		White, Reset, i.OS,
		White, Reset, i.Kernel,
		White, Reset, i.Uptime,
	)

	fmt.Println()

	fmt.Printf("%sSystem%s\n", Blue, Reset)
	fmt.Println("---------------------------------------------------------------")

	memPercent := uint64(0)
	if i.MemTotal > 0 {
		memPercent = i.MemUsed * 100 / i.MemTotal
	}

	fmt.Printf("Load Average : %s\n", i.Load)
	fmt.Printf("CPU Usage    : %.1f%%\n", i.CPUUsage)
	fmt.Printf(
		"Memory       : %dMB / %dMB (%d%%)\n",
		i.MemUsed,
		i.MemTotal,
		memPercent,
	)

	if i.SwapTotal == 0 {
		fmt.Println("Swap         : Disabled")
	} else {
		swapPercent := i.SwapUsed * 100 / i.SwapTotal
		fmt.Printf(
			"Swap         : %dMB / %dMB (%d%%)\n",
			i.SwapUsed,
			i.SwapTotal,
			swapPercent,
		)
	}

	fmt.Printf("Temperature  : %s\n", i.Temp)

	fmt.Println()
	fmt.Printf("%sDisks%s\n", Blue, Reset)
	fmt.Println("---------------------------------------------------------------")
	fmt.Println(i.Disks)

	fmt.Println()
	fmt.Printf("%sNetwork%s\n", Blue, Reset)
	fmt.Println("---------------------------------------------------------------")

	fmt.Printf(
		"Received : %.1f MB\n",
		float64(i.RX)/1024/1024,
	)

	fmt.Printf(
		"Sent     : %.1f MB\n",
		float64(i.TX)/1024/1024,
	)

	fmt.Printf("Sockets  : %d\n", i.Sockets)

	fmt.Println()
	fmt.Printf("%sServices%s\n", Blue, Reset)
	fmt.Println("---------------------------------------------------------------")

	if i.FailedUnits == 0 {
		fmt.Printf(
			"Failed systemd units : %s%d%s\n",
			Green, i.FailedUnits, Reset,
		)
	} else {
		fmt.Printf(
			"Failed systemd units : %s%d%s\n",
			Red, i.FailedUnits, Reset,
		)
	}

	if i.JournalError == 0 {
		fmt.Printf(
			"Journal errors       : %s%d%s\n",
			Green, i.JournalError, Reset,
		)
	} else {
		fmt.Printf(
			"Journal errors       : %s%d%s\n",
			Yellow, i.JournalError, Reset,
		)
	}

	fmt.Println()
	fmt.Printf("%sPackages%s\n", Blue, Reset)
	fmt.Println("---------------------------------------------------------------")
	fmt.Printf("Updates available : %d\n", i.Updates)

	fmt.Println()
	fmt.Printf("%sUsers%s\n", Blue, Reset)
	fmt.Println("---------------------------------------------------------------")
	fmt.Printf("Logged in users : %d\n", i.Users)

	fmt.Println()
	fmt.Println("===============================================================")
	fmt.Printf("MOTD load duration : %d ms\n", i.MotdDurationMs)
}
