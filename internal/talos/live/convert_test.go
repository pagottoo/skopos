package live

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/pagottoo/skopos/internal/talos"
)

func TestCPURatio(t *testing.T) {
	cases := []struct {
		name      string
		prev, cur cpuSample
		want      float64
		ok        bool
	}{
		{"half busy", cpuSample{total: 100, idle: 80}, cpuSample{total: 200, idle: 130}, 0.5, true},
		{"fully idle", cpuSample{total: 100, idle: 80}, cpuSample{total: 200, idle: 180}, 0, true},
		{"fully busy", cpuSample{total: 100, idle: 80}, cpuSample{total: 200, idle: 80}, 1, true},
		{"no time passed", cpuSample{total: 100, idle: 80}, cpuSample{total: 100, idle: 80}, 0, false},
		{"counters went backwards (reboot)", cpuSample{total: 500, idle: 400}, cpuSample{total: 10, idle: 5}, 0, false},
		{"idle grew more than total (rounding)", cpuSample{total: 100, idle: 80}, cpuSample{total: 110, idle: 95}, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := cpuRatio(tc.prev, tc.cur)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("got %v, %v; want %v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestCPUStep(t *testing.T) {
	now := time.Now()
	stored := func(age time.Duration) cpuEntry {
		return cpuEntry{sample: cpuSample{total: 100, idle: 80}, at: now.Add(-age), ratio: 0.25}
	}
	cur := cpuSample{total: 200, idle: 130} // half busy since the stored sample

	t.Run("no entry: a second sample is needed", func(t *testing.T) {
		if _, ok := cpuStep(cpuEntry{}, false, cur, now); ok {
			t.Fatal("got a usage from one sample")
		}
	})
	// Another poller asked a moment ago: the interval is too short to
	// measure, and replacing the sample would shorten the next one too.
	t.Run("younger than a second: the stored ratio, sample kept", func(t *testing.T) {
		prev := stored(300 * time.Millisecond)
		next, ok := cpuStep(prev, true, cur, now)
		if !ok || next != prev {
			t.Fatalf("got %+v, %v; want the stored entry unchanged", next, ok)
		}
	})
	t.Run("in between: computed against the stored sample, which is replaced", func(t *testing.T) {
		for _, age := range []time.Duration{time.Second, 5 * time.Second, time.Minute} {
			next, ok := cpuStep(stored(age), true, cur, now)
			if want := (cpuEntry{sample: cur, at: now, ratio: 0.5}); !ok || next != want {
				t.Fatalf("age %v: got %+v, %v; want %+v", age, next, ok, want)
			}
		}
	})
	t.Run("older than a minute: treated as absent", func(t *testing.T) {
		if _, ok := cpuStep(stored(time.Minute+time.Second), true, cur, now); ok {
			t.Fatal("used a sample from long ago")
		}
	})
	t.Run("counters went backwards (reboot): a second sample is needed", func(t *testing.T) {
		if _, ok := cpuStep(stored(5*time.Second), true, cpuSample{total: 10, idle: 5}, now); ok {
			t.Fatal("got a usage across a reboot")
		}
	})
}

func TestDedupeByIDKeepsTheFirstOfEachID(t *testing.T) {
	// Sorted by hostname, as discovery does: the two with one ID are not adjacent.
	refs := []nodeRef{
		{ID: "10.0.0.1", Hostname: "a"},
		{ID: "10.0.0.2", Hostname: "b"},
		{ID: "10.0.0.1", Hostname: "c"},
		{ID: "10.0.0.2", Hostname: "b"},
	}
	got := dedupeByID(refs)
	if len(got) != 2 || got[0].Hostname != "a" || got[1].Hostname != "b" {
		t.Fatalf("got %+v", got)
	}
	if got := dedupeByID(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil input: got %#v, want an empty, non-nil slice", got)
	}
}

func TestMemoryUsedBytes(t *testing.T) {
	// MemInfo is in kB; used is total minus free, cached and buffers.
	if got := memoryUsedBytes(8000, 1000, 2000, 500); got != 4500*1024 {
		t.Fatalf("got %d", got)
	}
	if got := memoryUsedBytes(100, 80, 30, 10); got != 0 {
		t.Fatalf("inconsistent counters: got %d, want 0", got)
	}
}

func TestRoleFromMachineType(t *testing.T) {
	cases := map[string]string{
		"controlplane": talos.RoleControlPlane,
		"init":         talos.RoleControlPlane,
		"worker":       talos.RoleWorker,
		"unknown":      talos.RoleWorker,
		"":             talos.RoleWorker,
	}
	for in, want := range cases {
		if got := roleFromMachineType(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestVersionFromImage(t *testing.T) {
	cases := map[string]string{
		"ghcr.io/siderolabs/kubelet:v1.32.3":               "v1.32.3",
		"ghcr.io/siderolabs/kubelet:v1.32.3@sha256:abcdef": "v1.32.3",
		"registry.local:5000/siderolabs/kubelet:v1.31.0":   "v1.31.0",
		"registry.local:5000/siderolabs/kubelet":           "",
		"ghcr.io/siderolabs/kubelet@sha256:abcdef":         "",
		"": "",
	}
	for in, want := range cases {
		if got := versionFromImage(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestTalosVersionFromOS(t *testing.T) {
	cases := map[string]string{
		"Talos (v1.9.5)": "v1.9.5",
		"Talos":          "",
		"":               "",
		"Talos (v1.9.5":  "",
	}
	for in, want := range cases {
		if got := talosVersionFromOS(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestServiceHealth(t *testing.T) {
	if got := serviceHealth(false, false, false); got != "unknown" {
		t.Errorf("no health reported: got %q", got)
	}
	if got := serviceHealth(true, true, true); got != "unknown" {
		t.Errorf("unknown flag wins: got %q", got)
	}
	if got := serviceHealth(true, false, true); got != "healthy" {
		t.Errorf("got %q", got)
	}
	if got := serviceHealth(true, false, false); got != "unhealthy" {
		t.Errorf("got %q", got)
	}
}

func TestIsRealMount(t *testing.T) {
	for source, want := range map[string]bool{
		"/dev/vda4":      true,
		"/dev/nvme0n1p3": true,
		"tmpfs":          false,
		"proc":           false,
		"overlay":        false,
		"":               false,
	} {
		if got := isRealMount(source); got != want {
			t.Errorf("%q: got %v, want %v", source, got, want)
		}
	}
}

func TestBuildEtcdJoinsMembersWithTheirStatus(t *testing.T) {
	members := []etcdMemberInfo{
		{id: 1, hostname: "cp-1", nodeID: "10.0.0.1"},
		{id: 2, hostname: "cp-2", nodeID: "10.0.0.2", learner: true},
		{id: 3, hostname: "cp-3", nodeID: "10.0.0.3"},
	}
	statuses := map[uint64]etcdStatusInfo{
		1: {leader: 1, dbSize: 300},
		2: {leader: 1, dbSize: 200},
		3: {err: errors.New("connection refused")},
	}
	got := buildEtcd(members, statuses, []string{"NOSPACE"}, nil, func(id uint64) string { return "id-" + string(rune('0'+id)) })

	if len(got.Members) != 3 {
		t.Fatalf("got %d members", len(got.Members))
	}
	m1, m2, m3 := got.Members[0], got.Members[1], got.Members[2]
	if m1.ID != "id-1" || m1.Hostname != "cp-1" || m1.NodeID != "10.0.0.1" || !m1.Leader || m1.DBSizeBytes != 300 || m1.Error != "" {
		t.Errorf("leader: %+v", m1)
	}
	if m2.Leader || !m2.Learner || m2.DBSizeBytes != 200 {
		t.Errorf("learner: %+v", m2)
	}
	if m3.Error != "connection refused" || m3.Leader || m3.DBSizeBytes != 0 {
		t.Errorf("unreachable: %+v", m3)
	}
	if len(got.Alarms) != 1 || got.Alarms[0] != "NOSPACE" || got.AlarmsError != "" {
		t.Errorf("alarms: %v, error %q", got.Alarms, got.AlarmsError)
	}
}

func TestBuildEtcdNeverReturnsNilSlices(t *testing.T) {
	got := buildEtcd(nil, nil, nil, nil, func(uint64) string { return "" })
	if got.Members == nil || got.Alarms == nil {
		t.Fatalf("got %+v", got)
	}
	got = buildEtcd(nil, nil, nil, errors.New("x"), func(uint64) string { return "" })
	if got.Members == nil || got.Alarms == nil {
		t.Fatalf("with an alarms error: got %+v", got)
	}
}

// Alarms that could not be read are unknown, not absent.
func TestBuildEtcdReportsAnAlarmListFailure(t *testing.T) {
	got := buildEtcd(nil, nil, []string{"NOSPACE"}, errors.New("deadline exceeded"), func(uint64) string { return "" })
	if got.AlarmsError != "deadline exceeded" {
		t.Errorf("AlarmsError = %q", got.AlarmsError)
	}
	if len(got.Alarms) != 0 {
		t.Errorf("Alarms = %v, want empty", got.Alarms)
	}
}

// A member with no status entry was never asked (for example, it has no node
// that Skopos could match). It is reported as such, not as healthy.
func TestBuildEtcdMarksMembersWithoutStatus(t *testing.T) {
	got := buildEtcd([]etcdMemberInfo{{id: 9, hostname: "cp-9"}}, map[uint64]etcdStatusInfo{}, nil, nil,
		func(uint64) string { return "x" })
	if got.Members[0].Error == "" {
		t.Fatal("member without status has no error")
	}
}

func TestKubeletVersionFromImages(t *testing.T) {
	// As a Talos 1.9 node lists them: by tag, by digest and by bare ID.
	real := []string{
		"gcr.io/etcd-development/etcd:v3.5.19",
		"gcr.io/etcd-development/etcd@sha256:c415170328bbb2cb497c79dbd8494b1c8d58886dccf95fbfdd3845c13c6d1ca3",
		"ghcr.io/siderolabs/kubelet:v1.32.3",
		"ghcr.io/siderolabs/kubelet@sha256:0b4bea893ea2eb8e41b5d7bc1dc04359060d5e32aba5f609d0c4994590a074a2",
		"sha256:0b4bea893ea2eb8e41b5d7bc1dc04359060d5e32aba5f609d0c4994590a074a2",
	}
	if got := kubeletVersionFromImages(real); got != "v1.32.3" {
		t.Errorf("got %q", got)
	}
	if got := kubeletVersionFromImages(append(real, "mirror.example:5000/kubelet:v1.32.3")); got != "v1.32.3" {
		t.Errorf("same version twice: got %q", got)
	}
	if got := kubeletVersionFromImages(append(real, "ghcr.io/siderolabs/kubelet:v1.31.0")); got != "" {
		t.Errorf("two versions: got %q, want none", got)
	}
	if got := kubeletVersionFromImages([]string{"example.com/not-kubelet:v1.0.0", "example.com/kubelet/other:v2.0.0"}); got != "" {
		t.Errorf("no kubelet image: got %q", got)
	}
	if got := kubeletVersionFromImages(nil); got != "" {
		t.Errorf("no images: got %q", got)
	}
}

func TestConfigNodes(t *testing.T) {
	cases := []struct {
		name             string
		nodes, endpoints []string
		want             []string
	}{
		{"nodes win", []string{"10.0.0.5"}, []string{"10.0.0.1"}, []string{"10.0.0.5"}},
		{"endpoints lose their port", nil, []string{"127.0.0.1:54694", "10.0.0.1", "cp.example.com:50000"}, []string{"127.0.0.1", "10.0.0.1", "cp.example.com"}},
		{"IPv6", nil, []string{"[fd00::1]:50000", "[fd00::2]", "fd00::3"}, []string{"fd00::1", "fd00::2", "fd00::3"}},
		{"URLs", nil, []string{"https://omni.example.com:443", "https://cp.example.com", "https://[fd00::1]:443/path"}, []string{"omni.example.com", "cp.example.com", "fd00::1"}},
		{"nothing", nil, nil, []string{}},
	}
	for _, tc := range cases {
		got := configNodes(tc.nodes, tc.endpoints)
		if got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %#v, want %#v", tc.name, got, tc.want)
		}
	}
}

func TestLinkUp(t *testing.T) {
	cases := []struct{ operUp, operUnknown, carrier, want bool }{
		{true, false, true, true},
		{false, true, true, true},   // lo, flannel.1
		{false, true, false, false}, // unknown and no carrier
		{false, false, false, false},
		{false, false, true, false}, // e.g. dormant
	}
	for _, tc := range cases {
		if got := linkUp(tc.operUp, tc.operUnknown, tc.carrier); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}
