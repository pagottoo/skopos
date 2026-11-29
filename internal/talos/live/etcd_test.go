package live

import (
	"testing"

	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
)

func TestMemberNodeMatchesByHostnameThenByPeerAddress(t *testing.T) {
	nodes := []nodeRef{
		{ID: "10.0.0.10", Hostname: "cp-a", Addresses: []string{"10.0.0.10"}},
		{ID: "10.0.0.1", Hostname: "10.0.0.1", Addresses: []string{"10.0.0.1", "fd00::1"}},
	}
	for _, tc := range []struct {
		name   string
		member *machineapi.EtcdMember
		want   string
	}{
		{"hostname", &machineapi.EtcdMember{Hostname: "cp-a"}, "10.0.0.10"},
		// A whole-address match: 10.0.0.1 must not match inside 10.0.0.10.
		{"peer address", &machineapi.EtcdMember{Hostname: "cp-b", PeerUrls: []string{"https://10.0.0.1:2380"}}, "10.0.0.1"},
		{"IPv6 peer address", &machineapi.EtcdMember{PeerUrls: []string{"https://[fd00::1]:2380"}}, "10.0.0.1"},
		{"no match", &machineapi.EtcdMember{Hostname: "cp-c", PeerUrls: []string{"https://10.0.0.100:2380"}}, ""},
		// A learner that has not started has no name; it must not match a nameless node.
		{"empty hostname", &machineapi.EtcdMember{}, ""},
	} {
		if got := memberNode(tc.member, nodes); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
