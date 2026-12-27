package motd

// Info contains the host metrics displayed by the login banner.
type Info struct {
	Version       string
	Hostname      string
	MachineID     string
	OS            string
	Kernel        string
	Architecture  string
	Uptime        string
	Date          string
	Load          string
	CPUPercent    float64
	MemTotalMB    uint64
	MemUsedMB     uint64
	SwapTotalMB   uint64
	SwapUsedMB    uint64
	Temperature   string
	RXBytes       uint64
	TXBytes       uint64
	NetIfaces     []NetIface
	Sockets       int
	Users         []UserSession
	Disks         []Disk
	InitSystem    string
	FailedUnits   int
	JournalErrors int
	Updates       int
	UpdateSource  string
	DurationMS    int64
}

// Disk describes a mounted filesystem.
type Disk struct {
	Filesystem string
	Size       string
	Used       string
	Available  string
	Percent    string
	Mountpoint string
}

type NetIface struct {
	Name string
	MAC  string
	Addr string
	MTU  int
}

type UserSession struct {
	Name     string
	Terminal string
	Host     string
}

// RenderOptions controls terminal output.
type RenderOptions struct {
	Color bool
}
