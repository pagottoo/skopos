package live

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/siderolabs/talos/pkg/machinery/api/common"
	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/resources/config"
	"github.com/siderolabs/talos/pkg/machinery/resources/hardware"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"
	"github.com/siderolabs/talos/pkg/machinery/resources/network"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/pagottoo/skopos/internal/talos"
)

// cpuSampleGap is how long to wait for a second CPU sample when there is no
// usable previous one. The counters are cumulative, so usage needs two.
const cpuSampleGap = 250 * time.Millisecond

// nodeSummary is a fleet row, with the unmet conditions from the machine
// status it was built from so the node page does not read it twice.
type nodeSummary struct {
	node       talos.Node
	conditions []talos.Condition
}

// summary asks one node for its fleet row. The calls every node must answer
// come first; any of them failing fails the summary. The rest is optional.
func (r *Reader) summary(ctx context.Context, c *client.Client, contextName string, ref nodeRef) (nodeSummary, error) {
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, ref.ID), nodeTimeout)
	defer cancel()

	fail := func(what string, err error) (nodeSummary, error) {
		return nodeSummary{}, fmt.Errorf("%s: %w", what, rpcErr(ctx, err))
	}

	n := talos.Node{ID: ref.ID, Hostname: ref.Hostname, Role: ref.Role, Addresses: slices.Clone(ref.Addresses)}

	// This is also the check that the node can be reached at all.
	versions, err := c.Version(ctx)
	if err != nil {
		return fail("version", err)
	}
	version, err := first(versions.GetMessages())
	if err != nil {
		return fail("version", err)
	}
	n.TalosVersion = version.GetVersion().GetTag()

	status, err := safe.StateGetByID[*runtime.MachineStatus](ctx, c.COSI, runtime.MachineStatusID)
	if err != nil {
		return fail("machine status", err)
	}
	n.Stage = status.TypedSpec().Stage.String()
	n.Ready = status.TypedSpec().Status.Ready
	conditions := make([]talos.Condition, 0, len(status.TypedSpec().Status.UnmetConditions))
	for _, u := range status.TypedSpec().Status.UnmetConditions {
		conditions = append(conditions, talos.Condition{Name: u.Name, Reason: u.Reason})
	}

	memories, err := c.Memory(ctx)
	if err != nil {
		return fail("memory", err)
	}
	memory, err := first(memories.GetMessages())
	if err != nil {
		return fail("memory", err)
	}
	mi := memory.GetMeminfo() // values in kB
	n.MemoryTotal = mi.GetMemtotal() * 1024
	n.MemoryUsed = memoryUsedBytes(mi.GetMemtotal(), mi.GetMemfree(), mi.GetCached(), mi.GetBuffers())

	stat, err := systemStat(ctx, c)
	if err != nil {
		return fail("system stat", err)
	}
	n.UptimeSeconds = max(0, int64(time.Since(time.Unix(int64(stat.GetBootTime()), 0)).Seconds()))

	// Without discovery the reference has only the address the user gave.
	if n.Hostname == ref.ID {
		if hn, err := safe.StateGetByID[*network.HostnameStatus](ctx, c.COSI, network.HostnameID); err == nil && hn.TypedSpec().Hostname != "" {
			n.Hostname = hn.TypedSpec().Hostname
		}
	}
	if n.Role == "" {
		n.Role = talos.RoleWorker
		if mt, err := safe.StateGetByID[*config.MachineType](ctx, c.COSI, config.MachineTypeID); err == nil {
			n.Role = roleFromMachineType(mt.MachineType().String())
		}
	}
	n.KubeletVersion = kubeletVersion(ctx, c)
	n.CPUUsage = r.cpuUsage(ctx, c, cpuKey{contextName, ref.ID}, sampleOf(stat.GetCpuTotal()))

	return nodeSummary{node: n, conditions: conditions}, nil
}

// systemStat has no wrapper on the client, so it goes through the raw one.
func systemStat(ctx context.Context, c *client.Client) (*machineapi.SystemStat, error) {
	resp, err := c.MachineClient.SystemStat(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, err
	}
	return first(resp.GetMessages())
}

// sampleOf leaves Guest and GuestNice out of the total: the kernel already
// counts guest time in User and Nice.
func sampleOf(s *machineapi.CPUStat) cpuSample {
	idle := s.GetIdle() + s.GetIowait()
	return cpuSample{
		total: s.GetUser() + s.GetNice() + s.GetSystem() + s.GetIrq() + s.GetSoftIrq() + s.GetSteal() + idle,
		idle:  idle,
	}
}

// cpuUsage compares cur with the node's previous sample. With no previous
// sample, or one that cannot be compared (the node rebooted), it waits and
// takes a second one. It returns 0 when usage cannot be determined.
func (r *Reader) cpuUsage(ctx context.Context, c *client.Client, key cpuKey, cur cpuSample) float64 {
	// ponytail: samples of nodes that left the cluster are never dropped;
	// prune against the discovered list if clusters churn through nodes.
	r.mu.Lock()
	prev, ok := r.cpu[key]
	r.cpu[key] = cur
	r.mu.Unlock()

	if ok {
		if usage, ok := cpuRatio(prev, cur); ok {
			return usage
		}
	}

	select {
	case <-ctx.Done():
		return 0
	case <-time.After(cpuSampleGap):
	}
	stat, err := systemStat(ctx, c)
	if err != nil {
		return 0
	}
	next := sampleOf(stat.GetCpuTotal())
	r.mu.Lock()
	r.cpu[key] = next
	r.mu.Unlock()
	usage, _ := cpuRatio(cur, next)
	return usage
}

// kubeletVersion is the tag of the kubelet image, or "" when it cannot be read.
func kubeletVersion(ctx context.Context, c *client.Client) string {
	// KubeletStatus exists from Talos 1.14. KubeletSpec has the image on
	// every version, but it is sensitive and needs os:admin.
	if ks, err := safe.StateGetByID[*k8s.KubeletStatus](ctx, c.COSI, k8s.KubeletID); err == nil && ks.TypedSpec().Image != "" {
		return versionFromImage(ks.TypedSpec().Image)
	}
	// Older Talos. The container list is no help: its "system" namespace is
	// the system containerd (apid, trustd), while the kubelet runs in the
	// "system" namespace of the CRI containerd, which only the image list
	// reaches.
	// ponytail: ImageList is deprecated in favour of the image service, which
	// the old servers this path is for do not have. Drop this fallback when
	// Talos versions before 1.14 no longer matter.
	stream, err := c.ImageList(ctx, common.ContainerdNamespace_NS_SYSTEM)
	if err != nil {
		return ""
	}
	var names []string
	for {
		image, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return kubeletVersionFromImages(names)
		}
		if err != nil {
			return ""
		}
		names = append(names, image.GetName())
	}
}

func (r *Reader) Cluster(ctx context.Context, contextName string) (talos.Cluster, error) {
	c, err := r.clientFor(contextName)
	if err != nil {
		return talos.Cluster{}, err
	}
	refs, err := r.nodes(ctx, c, contextName)
	if err != nil {
		return talos.Cluster{}, err
	}

	// One goroutine per node, each under its own timeout: a node that does
	// not answer becomes a row with an error instead of failing the fleet.
	nodes := make([]talos.Node, len(refs))
	var wg sync.WaitGroup
	for i, ref := range refs {
		wg.Go(func() {
			s, err := r.summary(ctx, c, contextName, ref)
			if err != nil {
				s.node = talos.Node{
					ID:           ref.ID,
					Hostname:     ref.Hostname,
					Role:         cmp.Or(ref.Role, talos.RoleWorker),
					Addresses:    slices.Clone(ref.Addresses),
					TalosVersion: ref.TalosVersion,
					Error:        err.Error(),
				}
			}
			nodes[i] = s.node
		})
	}
	name := r.clusterName(ctx, c, contextName)
	wg.Wait()

	// The caller went away; rows full of "context canceled" are no answer.
	if err := ctx.Err(); err != nil {
		return talos.Cluster{}, err
	}

	// Again by hostname: without discovery the names came from the nodes.
	slices.SortFunc(nodes, func(a, b talos.Node) int {
		return cmp.Or(cmp.Compare(a.Hostname, b.Hostname), cmp.Compare(a.ID, b.ID))
	})
	return talos.Cluster{Name: name, Nodes: nodes}, nil
}

func (r *Reader) Node(ctx context.Context, contextName, node string) (talos.NodeOverview, error) {
	c, err := r.clientFor(contextName)
	if err != nil {
		return talos.NodeOverview{}, err
	}
	ref, err := r.node(ctx, c, contextName, node)
	if err != nil {
		return talos.NodeOverview{}, err
	}

	// One budget for the summary and the hardware details together.
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, ref.ID), nodeTimeout)
	defer cancel()

	s, err := r.summary(ctx, c, contextName, ref)
	if err != nil {
		return talos.NodeOverview{}, err
	}
	out := talos.NodeOverview{Node: s.node, UnmetConditions: s.conditions}

	// Optional: there is no SMBIOS in containers and on some boards.
	if si, err := safe.StateGetByID[*hardware.SystemInformation](ctx, c.COSI, hardware.SystemInformationID); err == nil {
		out.Hardware.Manufacturer = si.TypedSpec().Manufacturer
		out.Hardware.ProductName = si.TypedSpec().ProductName
	}
	// One entry per logical CPU. Optional too.
	if resp, err := c.MachineClient.CPUInfo(ctx, &emptypb.Empty{}); err == nil {
		if m, err := first(resp.GetMessages()); err == nil && len(m.GetCpuInfo()) > 0 {
			out.Hardware.CPUModel = m.GetCpuInfo()[0].GetModelName()
			out.Hardware.CPUCores = len(m.GetCpuInfo())
		}
	}
	return out, nil
}
