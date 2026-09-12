package mount

import "os"

type Type string

const (
	TypeBind      Type = "bind"
	TypeVolume    Type = "volume"
	TypeTmpfs     Type = "tmpfs"
	TypeNamedPipe Type = "npipe"
	TypeCluster   Type = "cluster"
	TypeImage     Type = "image"
)

type Propagation string

const (
	PropagationRPrivate Propagation = "rprivate"
	PropagationPrivate  Propagation = "private"
	PropagationRShared  Propagation = "rshared"
	PropagationShared   Propagation = "shared"
	PropagationRSlave   Propagation = "rslave"
	PropagationSlave    Propagation = "slave"
)

type Mount struct {
	Type        Type        `json:"type,omitempty"`
	Source      string      `json:"source,omitempty"`
	Target      string      `json:"target,omitempty"`
	ReadOnly    bool        `json:"readOnly,omitempty"`
	Consistency Consistency `json:"consistency,omitempty"`

	BindOptions    *BindOptions    `json:"bindOptions,omitempty"`
	VolumeOptions  *VolumeOptions  `json:"volumeOptions,omitempty"`
	ImageOptions   *ImageOptions   `json:"imageOptions,omitempty"`
	TmpfsOptions   *TmpfsOptions   `json:"tmpfsOptions,omitempty"`
	ClusterOptions *ClusterOptions `json:"clusterOptions,omitempty"`
}

type Consistency string

const (
	ConsistencyFull      Consistency = "consistent"
	ConsistencyCached    Consistency = "cached"
	ConsistencyDelegated Consistency = "delegated"
	ConsistencyDefault   Consistency = "default"
)

type BindOptions struct {
	Propagation            Propagation `json:"propagation,omitempty"`
	NonRecursive           bool        `json:"nonRecursive,omitempty"`
	CreateMountpoint       bool        `json:"createMountpoint,omitempty"`
	ReadOnlyNonRecursive   bool        `json:"readOnlyNonRecursive,omitempty"`
	ReadOnlyForceRecursive bool        `json:"readOnlyForceRecursive,omitempty"`
}

type VolumeOptions struct {
	NoCopy       bool              `json:"noCopy,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	Subpath      string            `json:"subpath,omitempty"`
	DriverConfig *Driver           `json:"driverConfig,omitempty"`
}

type ImageOptions struct {
	Subpath string `json:"subpath,omitempty"`
}

type Driver struct {
	Name    string            `json:"name,omitempty"`
	Options map[string]string `json:"options,omitempty"`
}

type TmpfsOptions struct {
	SizeBytes int64       `json:"sizeBytes,omitempty"`
	Mode      os.FileMode `json:"mode,omitempty"`
	Options   [][]string  `json:"options,omitempty"`
}

type ClusterOptions struct {
	// intentionally empty
}
