package live

import (
	"context"
	"errors"
	"testing"
	"time"

	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
)

type call = func(context.Context) (string, error)

var (
	errRefused = errors.New("connection refused")

	// hangs is a node that never answers: it returns when it is cancelled.
	hangs call = func(ctx context.Context) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	}
	fails    call = func(context.Context) (string, error) { return "", errRefused }
	succeeds call = func(context.Context) (string, error) { return "members", nil }
)

func TestFirstSuccessDoesNotWaitForACallThatHangs(t *testing.T) {
	start := time.Now()
	got, err := firstSuccess(context.Background(), []call{hangs, fails, succeeds})
	if err != nil || got != "members" {
		t.Fatalf("got %q, %v", got, err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("took %v: it waited for the call that hangs", elapsed)
	}
}

func TestFirstSuccessCancelsTheOthersAndLeavesNoGoroutine(t *testing.T) {
	ended := make(chan struct{})
	watched := func(ctx context.Context) (string, error) {
		defer close(ended)
		return hangs(ctx)
	}
	if _, err := firstSuccess(context.Background(), []call{watched, succeeds}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	default:
		t.Fatal("the losing call was still running when firstSuccess returned")
	}
}

func TestFirstSuccessReturnsAnErrorOnlyWhenAllFail(t *testing.T) {
	if _, err := firstSuccess(context.Background(), []call{fails, fails}); !errors.Is(err, errRefused) {
		t.Fatalf("got %v, want the calls' error", err)
	}
	if _, err := firstSuccess(context.Background(), []call{}); err == nil {
		t.Fatal("no calls: want an error")
	}
}

func TestFirstSuccessEndsWhenTheRequestIsCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := firstSuccess(ctx, []call{hangs, hangs}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want the request's deadline", err)
	}
}

func TestMemberNodeMatchesByPeerAddressThenByHostname(t *testing.T) {
	nodes := []nodeRef{
		{ID: "10.0.0.10", Hostname: "cp-a", Addresses: []string{"10.0.0.10"}},
		{ID: "10.0.0.1", Hostname: "10.0.0.1", Addresses: []string{"10.0.0.1", "fd00::1"}},
		// Two nodes can report one hostname; only the address tells them apart.
		{ID: "10.0.0.21", Hostname: "talos", Addresses: []string{"10.0.0.21"}},
		{ID: "10.0.0.22", Hostname: "talos", Addresses: []string{"10.0.0.22"}},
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
		{"peer address wins over a shared hostname", &machineapi.EtcdMember{Hostname: "talos", PeerUrls: []string{"https://10.0.0.22:2380"}}, "10.0.0.22"},
		{"hostname when the peer address is unknown", &machineapi.EtcdMember{Hostname: "cp-a", PeerUrls: []string{"https://10.9.9.9:2380"}}, "10.0.0.10"},
		{"no match", &machineapi.EtcdMember{Hostname: "cp-c", PeerUrls: []string{"https://10.0.0.100:2380"}}, ""},
		// A learner that has not started has no name; it must not match a nameless node.
		{"empty hostname", &machineapi.EtcdMember{}, ""},
	} {
		if got := memberNode(tc.member, nodes); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
