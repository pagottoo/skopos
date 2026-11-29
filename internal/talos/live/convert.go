package live

import (
	"strings"

	"github.com/pagottoo/skopos/internal/talos"
)

// cpuSample is a reading of a node's cumulative CPU time counters.
type cpuSample struct {
	total float64 // all states
	idle  float64 // idle plus waiting for I/O
}

// cpuRatio returns the busy fraction (0 to 1) between two samples. It reports
// false when the samples cannot be compared: no time passed, or the counters
// went backwards because the node rebooted.
func cpuRatio(prev, cur cpuSample) (float64, bool) {
	total := cur.total - prev.total
	if total <= 0 {
		return 0, false
	}
	busy := 1 - (cur.idle-prev.idle)/total
	return min(max(busy, 0), 1), true
}

// memoryUsedBytes computes used memory the way the Talos dashboard does. The
// inputs are the kernel's MemInfo values, in kB.
func memoryUsedBytes(totalKB, freeKB, cachedKB, buffersKB uint64) uint64 {
	notUsed := freeKB + cachedKB + buffersKB
	if notUsed >= totalKB {
		return 0
	}
	return (totalKB - notUsed) * 1024
}

// roleFromMachineType maps a Talos machine type to a Skopos role. "init" is
// the first control plane node of a cluster.
func roleFromMachineType(machineType string) string {
	switch machineType {
	case "controlplane", "init":
		return talos.RoleControlPlane
	}
	return talos.RoleWorker
}

// versionFromImage returns the tag of a container image reference, or "" when
// it has none. A registry port ("host:5000/name") is not a tag.
func versionFromImage(image string) string {
	image, _, _ = strings.Cut(image, "@")
	name := image[strings.LastIndex(image, "/")+1:]
	_, tag, found := strings.Cut(name, ":")
	if !found {
		return ""
	}
	return tag
}

// talosVersionFromOS extracts the version from a cluster member's operating
// system string, which looks like "Talos (v1.9.5)".
func talosVersionFromOS(os string) string {
	_, rest, found := strings.Cut(os, "(")
	if !found || !strings.HasSuffix(rest, ")") {
		return ""
	}
	return strings.TrimSuffix(rest, ")")
}

// serviceHealth maps a service's health report to the API's three words.
// reported is false when the service sent no health information at all.
func serviceHealth(reported, unknown, healthy bool) string {
	switch {
	case !reported || unknown:
		return "unknown"
	case healthy:
		return "healthy"
	}
	return "unhealthy"
}

// isRealMount reports whether a mount is backed by a device. The Talos mounts
// call lists every line of /proc/mounts, including pseudo-filesystems.
func isRealMount(source string) bool {
	return strings.HasPrefix(source, "/dev/")
}

// etcdMemberInfo is one entry of the etcd member list, with the node it runs on.
type etcdMemberInfo struct {
	id       uint64
	hostname string
	nodeID   string
	learner  bool
}

// etcdStatusInfo is one member's own status report, or the error from asking it.
type etcdStatusInfo struct {
	leader uint64 // the member ID this member believes is the leader
	dbSize int64
	err    error
}

// buildEtcd joins the member list with the status each member reported about
// itself. formatID renders a member ID the way etcd tools print it.
func buildEtcd(members []etcdMemberInfo, statuses map[uint64]etcdStatusInfo, alarms []string, formatID func(uint64) string) talos.Etcd {
	out := talos.Etcd{Members: make([]talos.EtcdMember, 0, len(members)), Alarms: append([]string{}, alarms...)}
	for _, m := range members {
		member := talos.EtcdMember{Hostname: m.hostname, NodeID: m.nodeID, ID: formatID(m.id), Learner: m.learner}
		status, asked := statuses[m.id]
		switch {
		case !asked:
			member.Error = "status not available: no node matched this member"
		case status.err != nil:
			member.Error = status.err.Error()
		default:
			member.Leader = status.leader == m.id
			member.DBSizeBytes = status.dbSize
		}
		out.Members = append(out.Members, member)
	}
	return out
}
