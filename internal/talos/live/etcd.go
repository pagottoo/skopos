package live

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sync"

	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/resources/etcd"

	"github.com/pagottoo/skopos/internal/talos"
)

func (r *Reader) Etcd(ctx context.Context, contextName string) (talos.Etcd, error) {
	c, err := r.clientFor(contextName)
	if err != nil {
		return talos.Etcd{}, err
	}
	refs, err := r.nodes(ctx, c, contextName)
	if err != nil {
		return talos.Etcd{}, err
	}

	// etcd runs on control plane nodes. Without discovery the roles are not
	// known, so every node is a candidate.
	candidates := make([]nodeRef, 0, len(refs))
	for _, ref := range refs {
		if ref.Role == talos.RoleControlPlane {
			candidates = append(candidates, ref)
		}
	}
	if len(candidates) == 0 {
		candidates = refs
	}

	// The member list is the same from any member: ask until one answers.
	var (
		listed   []*machineapi.EtcdMember
		answered string
	)
	err = errors.New("no node to ask about etcd")
	for _, ref := range candidates {
		if listed, err = etcdMembers(ctx, c, ref.ID); err == nil {
			answered = ref.ID
			break
		}
		if ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		return talos.Etcd{}, fmt.Errorf("etcd members: %w", err)
	}

	members := make([]etcdMemberInfo, 0, len(listed))
	for _, m := range listed {
		members = append(members, etcdMemberInfo{
			id:       m.GetId(),
			hostname: m.GetHostname(),
			nodeID:   memberNode(m, candidates),
			learner:  m.GetIsLearner(),
		})
	}
	slices.SortFunc(members, func(a, b etcdMemberInfo) int {
		return cmp.Or(cmp.Compare(a.hostname, b.hostname), cmp.Compare(a.id, b.id))
	})

	// Leader and database size are each member's own report, so every
	// member's node is asked, in parallel.
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		statuses = map[uint64]etcdStatusInfo{}
	)
	for _, m := range members {
		if m.nodeID == "" {
			continue
		}
		wg.Go(func() {
			status := etcdStatus(ctx, c, m)
			mu.Lock()
			statuses[m.id] = status
			mu.Unlock()
		})
	}
	alarms := etcdAlarms(ctx, c, answered)
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return talos.Etcd{}, err
	}
	return buildEtcd(members, statuses, alarms, etcd.FormatMemberID), nil
}

func etcdMembers(ctx context.Context, c *client.Client, nodeID string) ([]*machineapi.EtcdMember, error) {
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, nodeID), nodeTimeout)
	defer cancel()

	resp, err := c.EtcdMemberList(ctx, &machineapi.EtcdMemberListRequest{})
	if err != nil {
		return nil, rpcErr(ctx, err)
	}
	m, err := first(resp.GetMessages())
	if err != nil {
		return nil, err
	}
	return m.GetMembers(), nil
}

// memberNode finds the node an etcd member runs on: the one with the
// member's hostname, or with an address the member advertises to its peers.
// It returns "" when no node matches.
func memberNode(m *machineapi.EtcdMember, candidates []nodeRef) string {
	for _, ref := range candidates {
		if m.GetHostname() != "" && ref.Hostname == m.GetHostname() {
			return ref.ID
		}
	}
	for _, peer := range m.GetPeerUrls() {
		u, err := url.Parse(peer)
		if err != nil {
			continue
		}
		for _, ref := range candidates {
			if slices.Contains(ref.Addresses, u.Hostname()) {
				return ref.ID
			}
		}
	}
	return ""
}

func etcdStatus(ctx context.Context, c *client.Client, m etcdMemberInfo) etcdStatusInfo {
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, m.nodeID), nodeTimeout)
	defer cancel()

	resp, err := c.EtcdStatus(ctx)
	if err != nil {
		return etcdStatusInfo{err: rpcErr(ctx, err)}
	}
	msg, err := first(resp.GetMessages())
	if err != nil {
		return etcdStatusInfo{err: err}
	}
	status := msg.GetMemberStatus()
	// The status is the answering member's own. If the node turns out to run
	// another member, showing its numbers under this one would be wrong.
	if status.GetMemberId() != m.id {
		return etcdStatusInfo{err: fmt.Errorf("node %s answered for etcd member %s", m.nodeID, etcd.FormatMemberID(status.GetMemberId()))}
	}
	return etcdStatusInfo{leader: status.GetLeader(), dbSize: status.GetDbSize()}
}

// etcdAlarms returns the active alarm types, each once. Alarms are optional:
// on error there are none.
func etcdAlarms(ctx context.Context, c *client.Client, nodeID string) []string {
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, nodeID), nodeTimeout)
	defer cancel()

	alarms := []string{}
	resp, err := c.EtcdAlarmList(ctx)
	if err != nil {
		return alarms
	}
	for _, m := range resp.GetMessages() {
		for _, a := range m.GetMemberAlarms() {
			if a.GetAlarm() != machineapi.EtcdMemberAlarm_NONE {
				alarms = append(alarms, a.GetAlarm().String())
			}
		}
	}
	slices.Sort(alarms)
	return slices.Compact(alarms)
}
