package talos

const (
	RoleControlPlane = "controlplane"
	RoleWorker       = "worker"
)

type ContextList struct {
	Names   []string `json:"contexts"`
	Default string   `json:"default"`
}

type Cluster struct {
	Name  string `json:"name"`
	Nodes []Node `json:"nodes"`
}

// Node is one row of the fleet table. When the node could not be queried,
// Error is set and the fields that come from the node itself are empty.
type Node struct {
	// ID identifies the node in API paths. It is stable while the node is in
	// the cluster and is always set, even for a node that cannot be reached.
	// For a real cluster it is the address Skopos uses to reach the node.
	ID             string   `json:"id"`
	Hostname       string   `json:"hostname"`
	Role           string   `json:"role"`
	Addresses      []string `json:"addresses"`
	TalosVersion   string   `json:"talosVersion,omitempty"`
	KubeletVersion string   `json:"kubeletVersion,omitempty"`
	Stage          string   `json:"stage,omitempty"`
	Ready          bool     `json:"ready"`
	CPUUsage       float64  `json:"cpuUsage"` // 0 to 1
	MemoryUsed     uint64   `json:"memoryUsedBytes"`
	MemoryTotal    uint64   `json:"memoryTotalBytes"`
	UptimeSeconds  int64    `json:"uptimeSeconds"`
	Error          string   `json:"error,omitempty"`
}

type NodeOverview struct {
	Node
	Hardware        Hardware    `json:"hardware"`
	UnmetConditions []Condition `json:"unmetConditions"`
}

type Hardware struct {
	Manufacturer string `json:"manufacturer"`
	ProductName  string `json:"productName"`
	CPUModel     string `json:"cpuModel"`
	CPUCores     int    `json:"cpuCores"`
}

type Condition struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type Service struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	Health string `json:"health"` // "healthy", "unhealthy" or "unknown"
}

type Network struct {
	Addresses []Address `json:"addresses"`
	Links     []Link    `json:"links"`
	Routes    []Route   `json:"routes"`
}

type Address struct {
	Interface string `json:"interface"`
	Address   string `json:"address"`
}

type Link struct {
	Name string `json:"name"`
	MAC  string `json:"mac"`
	MTU  int    `json:"mtu"`
	Up   bool   `json:"up"`
}

type Route struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Metric      int    `json:"metric"`
}

type Disks struct {
	Disks  []Disk  `json:"disks"`
	Mounts []Mount `json:"mounts"`
}

type Disk struct {
	Device    string `json:"device"`
	Model     string `json:"model"`
	Type      string `json:"type"`
	SizeBytes uint64 `json:"sizeBytes"`
}

type Mount struct {
	Source         string `json:"source"`
	Target         string `json:"target"`
	Filesystem     string `json:"filesystem"`
	SizeBytes      uint64 `json:"sizeBytes"`
	AvailableBytes uint64 `json:"availableBytes"`
}

type Etcd struct {
	Members []EtcdMember `json:"members"`
	Alarms  []string     `json:"alarms"`
	// AlarmsError is set when the alarms could not be read. Alarms is then
	// empty, which does not mean there are none.
	AlarmsError string `json:"alarmsError,omitempty"`
}

type EtcdMember struct {
	Hostname string `json:"hostname"`
	// NodeID is the Node.ID of the member's node, for linking to it.
	NodeID      string `json:"nodeId"`
	ID          string `json:"id"`
	Leader      bool   `json:"leader"`
	Learner     bool   `json:"learner"`
	DBSizeBytes int64  `json:"dbSizeBytes"`
	Error       string `json:"error,omitempty"`
}
