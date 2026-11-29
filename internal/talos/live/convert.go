package live

import (
	"net"
	"net/url"
	"slices"
	"strings"
	"time"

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

// cpuEntry is what is remembered about a node's CPU between requests: the
// sample the last ratio was computed up to, when it was taken, and that ratio.
type cpuEntry struct {
	sample cpuSample
	at     time.Time
	ratio  float64
}

const (
	// cpuMinInterval is the shortest interval a ratio is computed over. The
	// kernel counters advance in 10 ms ticks, so with several pollers (two
	// browser tabs) a ratio over the few milliseconds since another request
	// is noise; those requests get the last ratio instead.
	cpuMinInterval = time.Second
	// cpuMaxInterval is the longest: an average over more than this says
	// little about the node now.
	cpuMaxInterval = time.Minute
)

// cpuStep decides what to do with a new sample cur, taken at now, given the
// node's stored entry (has is false when there is none). When ok is true,
// next is the entry to store and next.ratio the usage to report. When ok is
// false there is nothing to compare cur with (no entry, one that is too old,
// or counters that went backwards because the node rebooted) and the caller
// has to take a second sample.
func cpuStep(prev cpuEntry, has bool, cur cpuSample, now time.Time) (next cpuEntry, ok bool) {
	if !has {
		return cpuEntry{}, false
	}
	switch age := now.Sub(prev.at); {
	case age < cpuMinInterval:
		return prev, true
	case age > cpuMaxInterval:
		return cpuEntry{}, false
	}
	ratio, ok := cpuRatio(prev.sample, cur)
	if !ok {
		return cpuEntry{}, false
	}
	return cpuEntry{sample: cur, at: now, ratio: ratio}, true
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

// kubeletVersionFromImages finds the kubelet version among the names of the
// images a node holds, for Talos versions that do not report it. It returns ""
// unless exactly one version is there: after a Kubernetes upgrade the old
// image can still be around, and no version is better than the wrong one.
func kubeletVersionFromImages(names []string) string {
	var versions []string
	for _, name := range names {
		repo, _, _ := strings.Cut(name, "@")
		repo = repo[strings.LastIndex(repo, "/")+1:]
		if repo, _, _ = strings.Cut(repo, ":"); repo != "kubelet" {
			continue
		}
		if v := versionFromImage(name); v != "" && !slices.Contains(versions, v) {
			versions = append(versions, v)
		}
	}
	if len(versions) != 1 {
		return ""
	}
	return versions[0]
}

// configNodes returns the node addresses a talosconfig context gives when the
// cluster has no member list: its nodes, or else its endpoints. An endpoint
// may carry a port ("10.0.0.1:50000") or be a URL ("https://cp.example.com:443"),
// neither of which Talos accepts as a node target: only the host is kept.
func configNodes(nodes, endpoints []string) []string {
	if len(nodes) > 0 {
		return slices.Clone(nodes)
	}
	hosts := make([]string, 0, len(endpoints))
	for _, e := range endpoints {
		if strings.Contains(e, "://") {
			if u, err := url.Parse(e); err == nil && u.Hostname() != "" {
				hosts = append(hosts, u.Hostname())
				continue
			}
		}
		if host, _, err := net.SplitHostPort(e); err == nil {
			e = host
		}
		hosts = append(hosts, strings.Trim(e, "[]"))
	}
	return hosts
}

// dedupeByID keeps the first reference of each ID, in the order given. The ID
// is the key of a node: a talosconfig can list an address twice, and two
// cluster members with different hostnames can share a first address.
func dedupeByID(refs []nodeRef) []nodeRef {
	seen := make(map[string]bool, len(refs))
	out := make([]nodeRef, 0, len(refs))
	for _, ref := range refs {
		if !seen[ref.ID] {
			seen[ref.ID] = true
			out = append(out, ref)
		}
	}
	return out
}

// linkUp reports whether a network link works. The kernel reports the
// operational state "unknown" for links whose driver does not track it, such
// as the loopback and VXLAN interfaces; those count as up when they have
// carrier.
func linkUp(operUp, operUnknown, carrier bool) bool {
	return operUp || (operUnknown && carrier)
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
//
// alarmsErr is the error from listing the alarms, if that failed. The alarms
// are then unknown, which is not the same as none: the list is left empty and
// the error is reported next to it.
func buildEtcd(members []etcdMemberInfo, statuses map[uint64]etcdStatusInfo, alarms []string, alarmsErr error, formatID func(uint64) string) talos.Etcd {
	out := talos.Etcd{Members: make([]talos.EtcdMember, 0, len(members)), Alarms: []string{}}
	if alarmsErr != nil {
		out.AlarmsError = alarmsErr.Error()
	} else {
		out.Alarms = append(out.Alarms, alarms...)
	}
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
