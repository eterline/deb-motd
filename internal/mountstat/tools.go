package mountstat

var networkFS = map[string]struct{}{
	"nfs":        {},
	"nfs4":       {},
	"cifs":       {},
	"smb3":       {},
	"sshfs":      {},
	"fuse.sshfs": {},
	"9p":         {},
	"ceph":       {},
	"glusterfs":  {},
}

func IsNetworkFS(fsType string) bool {
	_, ok := networkFS[fsType]
	return ok
}

// MountInfo contains information about a mounted filesystem from mountinfo.
type MountInfo struct {
	MountID        int      `json:"mount_id"`
	ParentID       int      `json:"parent_id"`
	MajorMinor     string   `json:"major_minor"`
	Root           string   `json:"root"`
	MountPoint     string   `json:"mount_point"`
	MountOptions   []string `json:"mount_options"`
	OptionalFields []string `json:"optional_fields"`
	FSType         string   `json:"fs_type"`
	MountSource    string   `json:"mount_source"`
	SuperOptions   []string `json:"super_options"`
}

func (mnt MountInfo) IsNetwork() bool {
	return IsNetworkFS(mnt.FSType)
}
