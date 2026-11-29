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

	// The member list is the same from any member. All candidates are asked
	// at once and the first answer is used, so one that hangs costs nothing.
	type memberList struct {
		from    string // the node that answered
		members []*machineapi.EtcdMember
	}
	asks := make([]func(context.Context) (memberList, error), 0, len(candidates))
	for _, ref := range candidates {
		asks = append(asks, func(ctx context.Context) (memberList, error) {
			members, err := etcdMembers(ctx, c, ref.ID)
			return memberList{from: ref.ID, members: members}, err
		})
	}
	list, err := firstSuccess(ctx, asks)
	if err != nil {
		return talos.Etcd{}, fmt.Errorf("etcd members: %w", err)
	}

	members := make([]etcdMemberInfo, 0, len(list.members))
	for _, m := range list.members {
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
	alarms, alarmsErr := etcdAlarms(ctx, c, list.from)
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return talos.Etcd{}, err
	}
	return buildEtcd(members, statuses, alarms, alarmsErr, etcd.FormatMemberID), nil
}

// firstSuccess runs every call at once and returns the result of the first
// one that succeeds; the others are cancelled through their context. If all
// fail it returns the last error. It returns once every call has returned,
// which a call that honours its context does as soon as there is a winner,
// so no goroutine is left behind.
func firstSuccess[T any](ctx context.Context, calls []func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		result T
		found  bool
		err    = errors.New("no node to ask")
	)
	for _, call := range calls {
		wg.Go(func() {
			got, callErr := call(ctx)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case found:
			case callErr != nil:
				err = callErr
			default:
				result, found = got, true
				cancel()
			}
		})
	}
	wg.Wait()
	if !found {
		return result, err
	}
	return result, nil
}

func etcdMembers(ctx context.Context, c *client.Client, nodeID string) ([]*machineapi.EtcdMember, error) {
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, nodeID), etcdTimeout)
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

// memberNode finds the node an etcd member runs on: the one with an address
// the member advertises to its peers, or else the one with the member's
// hostname. The address comes first because hostnames are not unique: two
// nodes with the same one would both map to the first. It returns "" when no
// node matches.
func memberNode(m *machineapi.EtcdMember, candidates []nodeRef) string {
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
	for _, ref := range candidates {
		if m.GetHostname() != "" && ref.Hostname == m.GetHostname() {
			return ref.ID
		}
	}
	return ""
}

func etcdStatus(ctx context.Context, c *client.Client, m etcdMemberInfo) etcdStatusInfo {
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, m.nodeID), etcdTimeout)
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

// etcdAlarms returns the active alarm types, each once.
func etcdAlarms(ctx context.Context, c *client.Client, nodeID string) ([]string, error) {
	ctx, cancel := context.WithTimeout(client.WithNode(ctx, nodeID), etcdTimeout)
	defer cancel()

	alarms := []string{}
	resp, err := c.EtcdAlarmList(ctx)
	if err != nil {
		return nil, rpcErr(ctx, err)
	}
	for _, m := range resp.GetMessages() {
		for _, a := range m.GetMemberAlarms() {
			if a.GetAlarm() != machineapi.EtcdMemberAlarm_NONE {
				alarms = append(alarms, a.GetAlarm().String())
			}
		}
	}
	slices.Sort(alarms)
	return slices.Compact(alarms), nil
}
