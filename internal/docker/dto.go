package docker

type VersionDTO struct {
	Platform struct {
		Name string `json:"Name"`
	} `json:"Platform"`

	Version       string      `json:"Version"`
	APIVersion    string      `json:"ApiVersion"`
	MinAPIVersion string      `json:"MinAPIVersion"`
	Os            string      `json:"Os"`
	Arch          string      `json:"Arch"`
	Components    []Component `json:"Components"`
	GitCommit     string      `json:"GitCommit"`
	GoVersion     string      `json:"GoVersion"`
	KernelVersion string      `json:"KernelVersion"`
	BuildTime     string      `json:"BuildTime"`
}

type Component struct {
	Name    string            `json:"Name"`
	Version string            `json:"Version"`
	Details map[string]string `json:"Details"`
}

type ImageDTO struct {
	Containers  int               `json:"Containers"`
	Created     int64             `json:"Created"`
	ID          string            `json:"Id"`
	Labels      map[string]string `json:"Labels"`
	ParentID    string            `json:"ParentId"`
	RepoDigests []string          `json:"RepoDigests"`
	RepoTags    []string          `json:"RepoTags"`
	SharedSize  int64             `json:"SharedSize"`
	Size        int64             `json:"Size"`

	Descriptor struct {
		MediaType string `json:"mediaType"`
		Digest    string `json:"digest"`
		Size      int64  `json:"size"`
	} `json:"Descriptor"`
}

type ContainerDTO struct {
	ID              string                   `json:"Id"`
	Names           []string                 `json:"Names"`
	Image           string                   `json:"Image"`
	ImageID         string                   `json:"ImageID"`
	Command         string                   `json:"Command"`
	Created         int64                    `json:"Created"`
	Ports           []ContainerPort          `json:"Ports"`
	SizeRw          *int64                   `json:"SizeRw,omitempty"`
	SizeRootFs      *int64                   `json:"SizeRootFs,omitempty"`
	Labels          map[string]string        `json:"Labels"`
	State           string                   `json:"State"`
	Status          string                   `json:"Status"`
	HostConfig      ContainerHostConfig      `json:"HostConfig"`
	Mounts          []ContainerMount         `json:"Mounts"`
	NetworkSettings ContainerNetworkSettings `json:"NetworkSettings"`
	Health          *ContainerHealth         `json:"Health,omitempty"`
}

type ContainerPort struct {
	IP          string `json:"IP,omitempty"`
	PrivatePort uint16 `json:"PrivatePort"`
	PublicPort  uint16 `json:"PublicPort,omitempty"`
	Type        string `json:"Type"`
}

type ContainerHostConfig struct {
	NetworkMode string            `json:"NetworkMode"`
	Annotations map[string]string `json:"Annotations,omitempty"`
}

type ContainerMount struct {
	Type        string `json:"Type"`
	Name        string `json:"Name,omitempty"`
	Source      string `json:"Source"`
	Destination string `json:"Destination"`
	Driver      string `json:"Driver,omitempty"`
	Mode        string `json:"Mode"`
	RW          bool   `json:"RW"`
	Propagation string `json:"Propagation,omitempty"`
}

type ContainerNetworkSettings struct {
	Networks map[string]ContainerNetwork `json:"Networks"`
}

type ContainerNetwork struct {
	NetworkID           string `json:"NetworkID"`
	EndpointID          string `json:"EndpointID"`
	Gateway             string `json:"Gateway"`
	IPAddress           string `json:"IPAddress"`
	IPPrefixLen         int    `json:"IPPrefixLen"`
	IPv6Gateway         string `json:"IPv6Gateway"`
	GlobalIPv6Address   string `json:"GlobalIPv6Address"`
	GlobalIPv6PrefixLen int    `json:"GlobalIPv6PrefixLen"`
	MacAddress          string `json:"MacAddress"`
}

type ContainerHealth struct {
	FailingStreak int    `json:"FailingStreak"`
	Status        string `json:"Status"`
}

type VolumeListDTO struct {
	Volumes  []Volume `json:"Volumes"`
	Warnings []string `json:"Warnings"`
}

type Volume struct {
	CreatedAt  string            `json:"CreatedAt,omitempty"`
	Driver     string            `json:"Driver"`
	Labels     map[string]string `json:"Labels"`
	Mountpoint string            `json:"Mountpoint"`
	Name       string            `json:"Name"`
	Options    map[string]string `json:"Options"`
	Scope      string            `json:"Scope"`
	Status     map[string]any    `json:"Status,omitempty"`
	UsageData  *VolumeUsageData  `json:"UsageData,omitempty"`
}

type VolumeUsageData struct {
	RefCount int64 `json:"RefCount"`
	Size     int64 `json:"Size"`
}
