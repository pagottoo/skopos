# Talos Go client API reference (machinery v1.14.7)

Date: 2026-11-29

Every statement below is marked with how it was verified. The companion file `talos-client-probe.go.txt` is a program that compiles against the module and was never run.

Markings:

- **VERIFIED**: quoted from source (file path given) or printed by `go doc`, or "VERIFIED (probe)": the name, type and field compile in the companion program. The companion program's inline comments are notes, not proof; where a comment makes a behavioural claim, its status is the one given here.
- **OBSERVED**: seen in an offline test of talosconfig parsing and client construction, run against temporary files with no cluster involved.
- **UNVERIFIED**: not confirmed from source or by compilation.

Path placeholders:

- `M` = root of the module `github.com/siderolabs/talos/pkg/machinery@v1.14.7` in the Go module cache.
- `T` = root of the full Talos source `github.com/siderolabs/talos@v1.14.7` in the Go module cache (used for server-side behaviour and RBAC).
- Machinery v1.8.4, v1.9.5, v1.10.0, v1.11.0, v1.12.0, v1.13.0 and v1.13.13 were also read for comparison.

Functions in the companion program, one per item: `s2DefaultPaths`, `s2OpenSideEffecting`, `s2OpenReadOnly`, `s2ClientForContext`, `s3OneNode`, `s3ManyClientSide`, `s3ManyServerSide`, `s4Members`, `s4ClusterName`, `s4NoDiscovery`, `s5Versions`, `s5MachineStatus`, `s5CPUMemUptime`, `s5Hardware`, `s5Services`, `s5Network`, `s5Disks`, `s5Mounts`, `s5Etcd`, `s5Logs`, `s5Dmesg`, `s5ManualStream`, `s5Lines`, `s7Lifecycle`.

## Reference

### 1. Module and versions

- **Latest stable:** `github.com/siderolabs/talos/pkg/machinery v1.14.7`. Pre-releases up to `v1.15.0-beta.1` exist. VERIFIED (`go list -m -versions`).
- **Go requirement:** `go 1.26.5` (`M/go.mod`). VERIFIED.
- **Go 1.26.2 does not build it as-is.** VERIFIED: `GOTOOLCHAIN=local go build ./...` gives `go: go.mod requires go >= 1.26.5 (running go 1.26.2; GOTOOLCHAIN=local)`.
  - With the default `GOTOOLCHAIN=auto`, Go downloads go1.26.5 and rewrites the consumer's `go.mod` to `go 1.26.5`.
  - `go` directives of other releases (VERIFIED from their `go.mod`):

    | machinery | go directive |
    |---|---|
    | v1.8.4 | 1.22.7 |
    | v1.9.5 | 1.23.3 |
    | v1.10.0 | 1.24.0 |
    | v1.11.0 | 1.24.0 |
    | v1.12.0 | 1.25.3 |
    | v1.13.0 | 1.26.1 |
    | v1.13.13 | 1.26.6 |
    | v1.14.7 | 1.26.5 |

  - Whether v1.13.0 builds on 1.26.2 was not tested. It also lacks `client/multiplex` and `k8s.KubeletStatus`.
- **Compatibility with older API servers:** no explicit statement was found in the machinery module. UNVERIFIED as a documented policy. What the source implies:
  - `Version`, `Memory`, `Mounts`, `ServiceList`, `Disks`, `Logs`, `Dmesg`, `EtcdMemberList`, `EtcdStatus`, `EtcdAlarmList` and `WithNode` exist with the same signatures in the v1.8.4 and v1.9.5 clients. VERIFIED (grep of `client/client.go`, `client/context.go`).
  - talosctl 1.14 handles old servers by falling back on `codes.Unimplemented` (`T/cmd/talosctl/cmd/talos/image.go:175`, `upgrade.go:90`). The dashboard tolerates `codes.PermissionDenied` on COSI watches (`T/internal/pkg/dashboard/resourcedata/resourcedata.go:127`). VERIFIED.
  - A 1.14.7 server answers an unknown COSI type with `PermissionDenied "resource type %q is not supported"` (`T/internal/app/resources/access.go`). VERIFIED for 1.14.7 only; behaviour of a v1.9 server is UNVERIFIED.
  - Protobuf deprecations carry removal versions: `Upgrade`, `ImageList`, `ImagePull` go in "v1.18"; `common.Metadata` goes in "v2.0" (`T/api/machine/machine.proto:94`, `T/api/common/common.proto:60`). VERIFIED.
- **When each resource type appeared in machinery** (VERIFIED by file presence per version; whether a given server populates it is UNVERIFIED):

  | Resource | First seen |
  |---|---|
  | `cluster.Info`, `block.Disk`, `block.VolumeStatus`, `runtime.MountStatus`, `hardware.Processor`, `perf.CPU`, `etcd.Member`, `runtime.MachineStatus` | ≤ 1.8 |
  | `block.MountStatus`, `runtime.Version` | 1.10 |
  | `k8s.KubeletStatus`, `hardware.CPUCore`, `client/multiplex`, deprecation of `client.WithNodes` | 1.14 only (absent in 1.13.0) |

- **Direct requires after `go mod tidy`:**
  - `github.com/siderolabs/talos/pkg/machinery v1.14.7`
  - `github.com/cosi-project/runtime v1.16.3` (`pkg/safe`, `pkg/state`, `pkg/resource`)
  - `google.golang.org/grpc v1.83.2`
  - `google.golang.org/protobuf v1.36.12` (`emptypb`)
  - `github.com/hashicorp/go-multierror v1.1.1` (only needed to unpack errors from the deprecated `WithNodes`)
- **Dependency graph size.** VERIFIED:
  - `go list -m all | wc -l` = 165 (164 modules plus the main one).
  - `go.mod` after tidy has 53 requires (5 direct, 48 indirect).
  - 47 third-party modules are actually compiled in.
  - The unstripped darwin/arm64 binary of the trivial companion program is 43.8 MB.

### 2. Reading a talosconfig

Import `clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"`. All VERIFIED (probe plus `M/client/config/config.go`, `path.go`).

```go
type Config struct {
	Context  string              `yaml:"context"`
	Contexts map[string]*Context `yaml:"contexts"`
	// unexported: path Path
}
type Context struct {
	DeprecatedTarget string   `yaml:"target,omitempty"`
	Endpoints        []string `yaml:"endpoints"`
	Nodes            []string `yaml:"nodes,omitempty"`
	CA               string   `yaml:"ca,omitempty"`
	Crt              string   `yaml:"crt,omitempty"`
	Key              string   `yaml:"key,omitempty"`
	Auth             Auth     `yaml:"auth,omitempty"`
	Cluster          string   `yaml:"cluster,omitempty"`
	ProxyURL         string   `yaml:"proxy-url,omitempty"`
}
type Path struct { Path string; WriteAllowed bool }
func Open(path string) (*Config, error)
func FromString(p string) (c *Config, err error)
func FromBytes(b []byte) (c *Config, err error)
func ReadFrom(r io.Reader) (c *Config, err error)
func GetDefaultPaths() ([]Path, error)
func GetTalosDirectory() (string, error)
func (c *Config) Path() Path
```

- **Path resolution is exposed.** `GetDefaultPaths()` returns, in order:
  1. `$TALOSCONFIG`, if the variable is set
  2. `<talos dir>/config`, where talos dir is `$TALOS_HOME` if absolute, else `~/.talos`
  3. `/var/run/secrets/talos.dev/config` (not writable)

  Constants: `constants.TalosConfigEnvVar="TALOSCONFIG"`, `TalosHomeEnvVar="TALOS_HOME"`, `TalosDir=".talos"`, `TalosconfigFilename="config"`, `ServiceAccountMountPath="/var/run/secrets/talos.dev"`.
- **talosctl's rule:** the `--talosconfig` flag (default `""`) goes to `clientconfig.Open(flag)` (`T/cmd/talosctl/cmd/talos/root.go:96`, `T/cmd/talosctl/pkg/talos/global/factory.go` `buildClientFromConfig`). `Open("")` takes the first default path that exists (`firstValidPath`).
- **`Open` writes to disk.**
  - With an explicit missing path, `ensure()` creates the parent dir (0700) and the file (0600) containing `context: ""\ncontexts: {}\n`, then returns an empty config and `err=nil`. OBSERVED.
  - `Open("")` with no existing default file creates the first writable default path. OBSERVED: it created the `$TALOSCONFIG` path.
  - `client.WithConfigFromFile` and `client.WithDefaultConfig` call `Open`, so they have the same side effect.
  - The side-effect-free route is `os.ReadFile` + `clientconfig.FromBytes`, with the path taken from `GetDefaultPaths()`.
- **Empty and invalid input.** OBSERVED:
  - `FromBytes(nil)` returns a non-nil empty `*Config` and `err == io.EOF`.
  - A file with `contexts: {}` gives `err=nil` and an empty map.
  - Invalid YAML gives a `go-yaml load error ...`.
- **Listing:** context names are the keys of `cfg.Contexts`, the current context is `cfg.Context`, and per context you read `.Endpoints` and `.Nodes`. A legacy `target:` is folded into `Endpoints` on load.
- **Client for a named context** (import `github.com/siderolabs/talos/pkg/machinery/client`):

```go
func New(_ context.Context, opts ...OptionFunc) (c *Client, err error)
func WithConfig(cfg *clientconfig.Config) OptionFunc
func WithContextName(name string) OptionFunc
func WithConfigContext(cfg *clientconfig.Context) OptionFunc
func WithEndpoints(endpoints ...string) OptionFunc
func WithDefaultGRPCDialOptions() OptionFunc
func WithGRPCDialOptions(opts ...grpc.DialOption) OptionFunc
func WithTLSConfig(tlsConfig *tls.Config) OptionFunc
func (c *Client) GetConfigContext() *clientconfig.Context
func (c *Client) GetEndpoints() []string
func (c *Client) GetClusterName() string
```

- **`New` error behaviour.** OBSERVED:
  - Empty config: `failed to determine endpoints`.
  - Unknown context name: also `failed to determine endpoints`, not "context not found". Validate the name against `cfg.Contexts` first.
  - Context with no endpoints: `failed to determine endpoints`.
  - Valid context with nothing listening: `err=nil`, connection state `IDLE`. `New` ignores its ctx and does not dial (`grpc.NewClient`).
- **Other source facts.** VERIFIED (`M/client/connection.go`, `M/client/grpc_connection_wrapper.go`):
  - The default port 50000 (`constants.ApidPort`) is appended to endpoints.
  - More than one endpoint uses a round-robin resolver.
  - A non-empty `Context.Cluster` is sent as gRPC metadata `context` (Omni and proxy setups).

### 3. Targeting nodes

VERIFIED (probe plus `M/client/context.go`, `M/client/reply.go`, `M/client/multiplex/*.go`, `T/internal/app/apid/pkg/director/director.go`).

```go
func WithNode(ctx context.Context, node string) context.Context
// Deprecated: Use WithNode and client-side multiplexing instead. This might be removed in a future release.
func WithNodes(ctx context.Context, nodes ...string) context.Context
```

- **One node:** `WithNode` sets metadata `node`. apid proxies one-to-one with no aggregation, and errors come back as ordinary gRPC status errors. No metadata means the endpoint node itself.
- **Several nodes, supported path:** package `github.com/siderolabs/talos/pkg/machinery/client/multiplex` (new in 1.14):

```go
type Response[ResponseT any] struct { Node string; Payload ResponseT; Err error }
func Unary[ResponseT any](ctx context.Context, nodes []string, initiate func(context.Context) (ResponseT, error)) <-chan Response[ResponseT]
func Streaming[ResponseT any](ctx context.Context, nodes []string, initiate func(context.Context) (grpc.ServerStreamingClient[ResponseT], error)) <-chan Response[*ResponseT]
```

  It runs one goroutine per node, each calling `client.WithNode(ctx, node)` on the same `*Client`. The per-node error is in `Response.Err`. The channel closes when all nodes are done.
- **Several nodes, legacy path:** `WithNodes` sets metadata `nodes` and apid aggregates.
  - The server logs "using deprecated nodes proxying".
  - Aggregation is allowed only for methods under `/machine.MachineService/`, `/cluster.ClusterService/`, `/inspect.InspectService/`, `/storage.StorageService/`, `/time.TimeService/`.
  - COSI calls with `nodes` are rejected: `InvalidArgument "one-2-many proxying is not supported for method ..."`.
- **Per-node errors on the legacy path:** each `Messages[i].Metadata` (`*common.Metadata{Hostname, Error string; Status *status.Status}`, all deprecated) identifies the node. `client.FilterMessages` strips failed entries and returns a `*multierror.Error` of:

```go
type NodeError struct { Node string; Err error }   // Error(), Unwrap()
func FilterMessages[V any, T Message[V], MR MessageResponse[V, T]](resp MR, err error) (MR, error)
func StatusCode(err error) codes.Code   // unwraps multierror
func Status(err error) *status.Status
```

  `resp` is nil if every node failed. Without `WithNodes`, `Metadata` is nil. That `Metadata.Hostname` equals the node string as passed is UNVERIFIED (it is set in siderolabs/grpc-proxy, which was not read).
- **Forwarding needs an endpoint that can forward.** If apid has no remote backend factory, `node` gives `PermissionDenied "no request forwarding"` unless the target is the local node (`director.go` `singleDirector`). The factory is nil when `clientTLSConfig == nil` (`T/internal/app/apid/service.go:65`). That this is the case on worker nodes is UNVERIFIED.

### 4. Discovering nodes

VERIFIED (probe plus `M/resources/cluster/member.go`, `info.go`, `identity.go`).

- **Resource:** namespace `cluster.NamespaceName = "cluster"`, type `cluster.MemberType = "Members.cluster.talos.dev"`, ID = node name (`m.Metadata().ID()`).

```go
type Member = typed.Resource[MemberSpec, MemberExtension]
type MemberSpec struct {
	NodeID          string        `yaml:"nodeId" protobuf:"1"`
	Addresses       []netip.Addr  `yaml:"addresses" protobuf:"2"`
	Hostname        string        `yaml:"hostname" protobuf:"3"`
	MachineType     machine.Type  `yaml:"machineType" protobuf:"4"`
	OperatingSystem string        `yaml:"operatingSystem" protobuf:"5"`
	ControlPlane    *ControlPlane `yaml:"controlPlane,omitempty" protobuf:"6"`
}
```

- **`machine.Type`** (`github.com/siderolabs/talos/pkg/machinery/config/machine`): `TypeUnknown`, `TypeInit`, `TypeControlPlane`, `TypeWorker`. `String()` gives "unknown", "init", "controlplane", "worker". `IsControlPlane() bool` exists. Map `init` to controlplane for the UI.
- **`OperatingSystem`** is formatted `fmt.Sprintf("%s (%s)", version.Name, version.Tag)` (`T/internal/app/machined/pkg/controllers/cluster/local_affiliate.go:234`), i.e. the Talos tag in parentheses.
- **Listing** (`c.COSI` is a `state.State`; packages `github.com/cosi-project/runtime/pkg/safe` and `pkg/state`):

```go
func StateListAll[T generic.ResourceWithRD](ctx context.Context, st state.CoreStateReader, opts ...state.ListOption) (List[T], error)
func StateGetByID[T generic.ResourceWithRD](ctx context.Context, st state.CoreStateReader, id resource.ID, ...) (T, error)
func IsNotFoundError(err error) bool   // package state
```

  Usage: `safe.StateListAll[*cluster.Member](ctx, c.COSI)`, iterate with `list.All()`, read `m.TypedSpec()`. Add `client.WithNode` to ask a specific node.
- **Cluster name:** `cluster.Info`, type `Infos.cluster.talos.dev`, namespace `cluster`, ID `cluster.InfoID = "current"`, spec `InfoSpec{ClusterID, ClusterName string}`.
  - The type exists in machinery from 1.8 on; whether a 1.9 server populates it is UNVERIFIED.
  - `Context.Cluster` in the talosconfig is the proxy/Omni cluster name and is normally empty.
  - Fallback: the context name.
- **Discovery disabled:** affiliates are removed (`discovery_service.go:237`: "discovery is disabled: stop all clients and let the output reconcile clean up affiliates"), and the local affiliate is only filled when a registry is enabled (`local_affiliate.go:226`). So `Members` is empty. What remains is the talosconfig context's `Nodes` and `Endpoints`, plus per-node resources (all compiled in `s4NoDiscovery`):

  | Resource | Type, namespace, ID | Fields |
  |---|---|---|
  | `network.HostnameStatus` | `HostnameStatuses.net.talos.dev`, "network", `network.HostnameID="hostname"` | `Hostname`, `Domainname`, `FQDN()` |
  | `config.MachineType` | `MachineTypes.config.talos.dev`, "config", `config.MachineTypeID="machine-type"` | `MachineType() machine.Type` |
  | `network.NodeAddress` | `NodeAddresses.net.talos.dev`, "network", `network.NodeAddressCurrentID="current"` (also `"default"`, `"accumulative"`) | `Addresses []netip.Prefix` |
  | `k8s.Nodename` | `Nodenames.kubernetes.talos.dev`, "k8s", `k8s.NodenameID="nodename"` | `Nodename` |
  | `cluster.Identity` | `Identities.cluster.talos.dev`, "cluster", `cluster.LocalIdentity="local"` | `NodeID` |

### 5. Per-node data

All calls are compiled in the companion program. In the type definitions below, each protobuf struct also carries `// Has unexported fields.`. Prefix every call with `client.WithNode(ctx, node)`.

**Talos version**

- `func (c *Client) Version(ctx context.Context, callOptions ...grpc.CallOption) (resp *machineapi.VersionResponse, err error)`
- Read `resp.Messages[0].Version.Tag` (`VersionInfo{Tag, Sha, Built, GoVersion, Os, Arch string}`). `Platform` is `*PlatformInfo{Name, Mode}`.
- COSI alternative, Talos ≥ 1.10 only: `runtime.Version`, type `Versions.runtime.talos.dev`, namespace "runtime", ID `"version"`, `VersionSpec{Name, Version string}`.

**Kubelet / Kubernetes version**

There is no dedicated field; it is the tag of the kubelet image. Three sources:

| Source | Availability | Role |
|---|---|---|
| `k8s.KubeletStatus` (`KubeletStatuses.kubernetes.talos.dev`, namespace "k8s", ID `k8s.KubeletID="kubelet"`, `KubeletStatusSpec{Image string}`) | Talos ≥ 1.14 only | reader OK |
| `k8s.KubeletSpec` (`KubeletSpecs.kubernetes.talos.dev`, same ID, `.Image`) | all versions | `Sensitivity: meta.Sensitive`, so `os:admin` only |
| `c.Containers(ctx, constants.SystemContainerdNamespace /* "system" */, common.ContainerDriver_CONTAINERD)`, entry with `Id == "kubelet"`, field `Image` | all versions | reader OK |

- Source comment at `T/internal/pkg/dashboard/resourcedata/resourcedata.go:114`: "KubeletSpec is sensitive (os:admin only), while KubeletStatus is not, but it is not available on older Talos versions".
- The `Containers` signature is `func (c *Client) Containers(ctx context.Context, namespace string, driver common.ContainerDriver, callOptions ...grpc.CallOption) (resp *machineapi.ContainersResponse, err error)`.
- That the kubelet container reports its image there on every version is UNVERIFIED; it needs a real node.

**Stage, readiness, unmet conditions**

`runtime.MachineStatus`: type `MachineStatuses.runtime.talos.dev`, namespace `runtime.NamespaceName = "runtime"`, ID `runtime.MachineStatusID = "machine"`.

```go
type MachineStatusSpec struct {
	Stage  MachineStage        `yaml:"stage" protobuf:"1"`
	Status MachineStatusStatus `yaml:"status" protobuf:"2"`
}
type MachineStatusStatus struct {
	Ready           bool             `yaml:"ready" protobuf:"1"`
	UnmetConditions []UnmetCondition `yaml:"unmetConditions" protobuf:"2"`
}
type UnmetCondition struct {
	Name   string `yaml:"name" protobuf:"1"`
	Reason string `yaml:"reason" protobuf:"2"`
}
```

`MachineStage.String()` values: "unknown", "booting", "installing", "maintenance", "running", "rebooting", "shutting down", "resetting", "upgrading" (`M/resources/runtime/machinestage.go`).

**CPU, memory, uptime**

- There is no `*Client` wrapper for `SystemStat`; use the raw client: `c.MachineClient.SystemStat(ctx, &emptypb.Empty{}) (*machineapi.SystemStatResponse, error)`.

```go
type SystemStat struct {
	Metadata        *common.Metadata
	BootTime        uint64
	CpuTotal        *CPUStat
	Cpu             []*CPUStat
	... IrqTotal, Irq, ContextSwitches, ProcessCreated, ProcessRunning, ProcessBlocked, SoftIrqTotal, SoftIrq
}
type CPUStat struct { User, Nice, System, Idle, Iowait, Irq, SoftIrq, Steal, Guest, GuestNice float64 }
```

- **CPU usage needs two samples.** The counters are cumulative from `/proc/stat` (`T/internal/app/machined/internal/server/v1alpha1/v1alpha1_monitoring.go:68`). Ratio = Δ(total − idle − iowait) / Δtotal.
- **Uptime:** `BootTime` is unix seconds. The dashboard computes `time.Since(time.Unix(int64(BootTime),0))` (`T/internal/pkg/dashboard/components/header.go:182`).
- **Memory:** `func (c *Client) Memory(ctx context.Context, callOptions ...grpc.CallOption) (resp *machineapi.MemoryResponse, err error)`, read `resp.Messages[0].Meminfo` (`*MemInfo`, all `uint64`: `Memtotal`, `Memfree`, `Memavailable`, `Buffers`, `Cached`, ...).
  - Units are kB: the dashboard multiplies by 1024 (`header.go:240`, `<< 10`).
  - The dashboard's "used" is `Memtotal − Memfree − Cached − Buffers` (`apidata/node.go:41`).
- **COSI alternatives** (namespace `perf.NamespaceName = "perf"`), refreshed server-side every 30 s (`T/internal/app/machined/pkg/controllers/perf/perf.go:20`):
  - `perf.CPU`: `CPUStats.perf.talos.dev`, ID `perf.CPUID="latest"`, `CPUSpec{CPU []CPUStat; CPUTotal CPUStat; ...}`. Still cumulative.
  - `perf.Memory`: `MemoryStats.perf.talos.dev`, ID `perf.MemoryID="latest"`, `MemorySpec{MemTotal, MemUsed, MemAvailable, ... uint64}`. The units of `MemorySpec` are UNVERIFIED.

**Hardware**

- **Manufacturer and product:** `hardware.SystemInformation`, type `SystemInformations.hardware.talos.dev`, namespace `hardware.NamespaceName = "hardware"`, ID `hardware.SystemInformationID = "systeminformation"`. Spec: `SystemInformationSpec{Manufacturer, ProductName, Version, BIOSVersion, SerialNumber, UUID, WakeUpType, SKUNumber string}`.
- **CPU via SMBIOS:** `hardware.Processor`, type `Processors.hardware.talos.dev`, one per socket. Spec: `ProcessorSpec{Socket, Manufacturer, ProductName string; MaxSpeed, BootSpeed, Status uint32; ...; CoreCount, CoreEnabled, ThreadCount uint32}`. Model is `ProductName`; cores are the sum of `CoreCount`.
- **CPU via /proc/cpuinfo:** `c.MachineClient.CPUInfo(ctx, &emptypb.Empty{}) (*machineapi.CPUInfoResponse, error)`, read `Messages[0].CpuInfo []*CPUInfo`, one entry per logical CPU, with `ModelName string`, `CpuCores uint32`, `PhysicalId`, `CoreId`, `Siblings`. Logical CPU count is `len(CpuInfo)`.
- UNVERIFIED: whether the SMBIOS resources exist in Docker or on ARM boards, and whether `ModelName` is filled on arm64.

**Services**

- `func (c *Client) ServiceList(ctx context.Context, callOptions ...grpc.CallOption) (resp *machineapi.ServiceListResponse, err error)`, read `Messages[0].Services []*ServiceInfo`.

```go
type ServiceInfo struct { Id string; State string; Events *ServiceEvents; Health *ServiceHealth }
type ServiceHealth struct { Unknown bool; Healthy bool; LastMessage string; LastChange *timestamppb.Timestamp }
```

- `State` strings (`T/internal/app/machined/pkg/system/events/events.go`): "Initialized", "Starting", "Preparing", "Waiting", "Running", "Stopping", "Finished", "Failed", "Skipped", "Unknown".
- Health mapping: `Unknown` → "unknown", else `Healthy` → "healthy" or "unhealthy".
- COSI alternative: `v1alpha1.Service`, type `Services.v1alpha1.talos.dev`, namespace "runtime", ID = service id, `ServiceSpec{Running, Healthy, Unknown bool}`. It has no state string.

**Network**

COSI only, namespace `network.NamespaceName = "network"`.

| Skopos field | Resource (type) | Fields |
|---|---|---|
| Addresses | `network.AddressStatus` (`AddressStatuses.net.talos.dev`) | `Address netip.Prefix`, `LinkName string` (also `Family`, `Scope`, `Flags`) |
| Links | `network.LinkStatus` (`LinkStatuses.net.talos.dev`), ID = link name | `HardwareAddr nethelpers.HardwareAddr` (`.String()`), `MTU uint32`, `OperationalState nethelpers.OperationalState` (up = `nethelpers.OperStateUp`), `LinkState bool`, `Kind string`, `Type nethelpers.LinkType`, method `Physical() bool` |
| Routes | `network.RouteStatus` (`RouteStatuses.net.talos.dev`) | `Destination netip.Prefix`, `Gateway netip.Addr`, `OutLinkName string`, `Priority uint32` (the metric), `Table`, `Family`, `Scope`, `Type`, `Protocol` |

Zero values of `Destination` and `Gateway` are the Go zero `netip` values (`IsValid() == false`). That a zero `Destination` means the default route is UNVERIFIED.

**Disks**

- **Legacy RPC:** `func (c *Client) Disks(ctx context.Context, callOptions ...grpc.CallOption) (resp *storageapi.DisksResponse, err error)` (import `github.com/siderolabs/talos/pkg/machinery/api/storage`), read `Messages[0].Disks []*Disk`.
  - Fields: `Size uint64`, `Model string`, `DeviceName string` ("/dev/sda"), `Type Disk_DiskType` (`.String()`; the constants start at `Disk_UNKNOWN = 0`; the server code uses `Disk_CD`, `Disk_NVME`, `Disk_SD`, `Disk_HDD`, `Disk_SSD`), `SystemDisk bool`, `Serial`, `Wwid`, `BusPath`, `Readonly`, ...
  - Not marked deprecated in the proto, and still served by 1.14.7, which rebuilds it from `block.Disk` (`T/internal/app/storaged/server.go:70`).
  - The talosctl command is gone: "`talosctl disks` is deprecated, please use `talosctl get disks`, `talosctl get systemdisk`, `talosctl get discoveredvolumes` instead" (`T/cmd/talosctl/cmd/talos/disks.go:19`).
- **Replacement:** `block.Disk`, type `Disks.block.talos.dev`, namespace `block.NamespaceName = "runtime"`, ID like `sda`. Present in machinery ≥ 1.8.
  - Spec fields: `DevPath string`, `Size uint64`, `PrettySize`, `Model`, `Serial`, `WWID`, `Transport string`, `Rotational bool`, `CDROM bool`, `Readonly bool`, `BusPath`, ...
  - There is no type field. The server derives it: CDROM → CD; Transport "nvme" → NVME; "mmc" → SD; Rotational → HDD; any other non-empty Transport → SSD (`storaged/server.go:91-101`).
  - System disk: `block.SystemDisk`, ID `block.SystemDiskID`, `SystemDiskSpec{DiskID, DevPath}`.

**Mounts**

- **Sizes:** `func (c *Client) Mounts(ctx context.Context, callOptions ...grpc.CallOption) (resp *machineapi.MountsResponse, err error)`, read `Messages[0].Stats []*MountStat{Filesystem string; Size uint64; Available uint64; MountedOn string}`.
  - `Filesystem` is the mount source (field 0 of `/proc/mounts`), not the filesystem type (`T/internal/app/machined/internal/server/v1alpha1/v1alpha1_server.go:1188`).
  - Sizes are in bytes, from statfs.
  - It lists every line of `/proc/mounts`, including pseudo-filesystems.
  - Not deprecated.
- **Filesystem type** comes only from COSI:
  - `block.MountStatus`: `MountStatuses.block.talos.dev`, namespace "runtime", Talos ≥ 1.10. Spec fields `Source`, `Target string`, `Filesystem block.FilesystemType` (`.String()`), `ReadOnly bool`.
  - `runtime.MountStatus`: `MountStatuses.runtime.talos.dev`, namespace "runtime", in machinery since ≤ 1.8, alias "mounts". Spec `MountStatusSpec{Source, Target, FilesystemType string; Options []string; Encrypted bool; ...}`.
  - `block.VolumeStatus`: `VolumeStatuses.block.talos.dev`, ≥ 1.8. Fields `Location`, `MountLocation`, `Size uint64`, `Filesystem`, `Phase`. It has no free-space field.
- No single API returns source, target, fs type, size and available together. Join `Mounts()` with a `MountStatus` on target.

**etcd** (control plane nodes only)

- **Members:** `func (c *Client) EtcdMemberList(ctx context.Context, req *machineapi.EtcdMemberListRequest, callOptions ...grpc.CallOption) (*machineapi.EtcdMemberListResponse, error)`. Request is `EtcdMemberListRequest{QueryLocal bool}`. Read `Messages[0].Members []*EtcdMember{Id uint64; Hostname string; PeerUrls, ClientUrls []string; IsLearner bool}`.
- **ID formatting:** `etcd.FormatMemberID(memberID uint64) string` and `etcd.ParseMemberID` (`github.com/siderolabs/talos/pkg/machinery/resources/etcd`).
- **Leader and DB size:** `func (c *Client) EtcdStatus(ctx context.Context, opts ...grpc.CallOption) (*machineapi.EtcdStatusResponse, error)`, doc "returns etcd status for the current member". Read `Messages[0].MemberStatus *EtcdMemberStatus{MemberId uint64; Leader uint64; DbSize int64; DbSizeInUse int64; IsLearner bool; Errors []string; RaftIndex, RaftTerm, RaftAppliedIndex uint64; ProtocolVersion, StorageVersion string}`.
  - It is per member, so call it on every control plane node (`s5Etcd` uses `multiplex.Unary`).
  - The leader is the member whose `MemberId == Leader`. The server maps `MemberId` from `resp.Header.MemberId` and `Leader` from `resp.Leader` (`v1alpha1_server.go:2243`).
- **Alarms:** `func (c *Client) EtcdAlarmList(ctx context.Context, opts ...grpc.CallOption) (*machineapi.EtcdAlarmListResponse, error)`, read `Messages[0].MemberAlarms []*EtcdMemberAlarm{MemberId uint64; Alarm EtcdMemberAlarm_AlarmType}`. `EtcdMemberAlarm_NONE = 0` and `EtcdMemberAlarm_NOSPACE` are verified; the other values were not listed.
- **Local member ID without calling etcd:** `etcd.Member`, type `EtcdMembers.etcd.talos.dev`, namespace "etcd", ID `etcd.LocalMemberID="local"`, `MemberSpec{MemberID string}`.

**Logs and dmesg (follow mode)**

```go
func (c *Client) Logs(ctx context.Context, namespace string, driver common.ContainerDriver, id string, follow bool, tailLines int32) (stream machineapi.MachineService_LogsClient, err error)
func (c *Client) Dmesg(ctx context.Context, follow, tail bool) (machineapi.MachineService_DmesgClient, error)
type MachineStream interface { Recv() (*common.Data, error); grpc.ClientStream }
func ReadStream(stream MachineStream) (io.ReadCloser, error)
type Data struct { Metadata *Metadata; Bytes []byte }   // package common
```

- **Service logs:** namespace `constants.SystemContainerdNamespace = "system"`, driver `common.ContainerDriver_CONTAINERD`, id = service id.
  - `tailLines >= 0` returns the last N lines and then follows; a negative value starts from the beginning (server: `if req.TailLines >= 0 { WithTailLines }`, `v1alpha1_server.go:1370`). talosctl's default is -1.
  - There is no "since" parameter.
  - The server opens a log buffer by id without checking it against the service list (`serviceLogChunker` → `Logging().ServiceLog(id)`), so validate the id against `ServiceList` first.
- **Dmesg:** `tail=true` means only new messages ("makes sense only when combined with --follow"). There is no line count and no "since".
  - Each stream message is one record, formatted `"%s: %7s: [%s]: %s"` = facility, priority, RFC3339Nano timestamp, message (`v1alpha1_server.go:1722`).
  - Whether each record ends in `\n` is UNVERIFIED (talosctl prints it with no added newline, which suggests it does). Normalise defensively.
- **Chunks to `io.Reader`:** `client.ReadStream(stream)` copies each `Data.Bytes` into an `io.Pipe` on a goroutine and calls `CloseSend`.
  - Log chunks are arbitrary byte slices, not lines. talosctl re-buffers and splits on newline (`T/cmd/talosctl/cmd/talos/logs.go:107`). A `bufio.Scanner` on the reader works.
  - Closing the returned reader does not cancel the RPC. The goroutine only exits on its next write. Cancel the ctx to stop the stream.
  - When the stream ends in an error, `Read` returns that error.

### 6. Permissions

Not defined in machinery. The table is `var rules = map[string]role.Set{...}` in `T/internal/app/machined/pkg/system/services/machined.go:39`, with `FallbackRoles: role.MakeSet(role.Admin)`. Role constants are in `M/role/role.go` (`role.Admin`, `role.Operator`, `role.Reader`). VERIFIED for 1.14.7; the table of a v1.9 server is UNVERIFIED.

- **Allowed for `os:reader`** (each rule is Admin, Operator, Reader):
  - MachineService: `Version`, `Memory`, `SystemStat`, `CPUInfo`, `LoadAvg`, `Hostname`, `ServiceList`, `Mounts`, `Containers`, `Logs`, `LogsContainers`, `Dmesg`, `Processes`, `Stats`, `DiskStats`, `NetworkDeviceStats`, `Events`
  - `/storage.StorageService/Disks`
  - `EtcdMemberList`, `EtcdStatus`, `EtcdAlarmList` (also `os:etcd:backup`)
  - `/cosi.resource.State/Get`, `/List`, `/Watch`
- **Nothing in section 5 needs operator or admin, with one exception:** `k8s.KubeletSpec`.
  - COSI reads are filtered per type by `AccessPolicy` (`T/internal/app/resources/access.go`): types declared `Sensitivity: meta.Sensitive` require `role.Admin`, otherwise `authz.ErrNotAuthorized`.
  - Other sensitive types to stay away from include `config.MachineConfig`, `cluster.Config`, `secrets.*`, `network.LinkSpec`, `block.VolumeConfig`, `kubespan.Identity`.
  - None of the other resources used here declare `Sensitive`. That an unset sensitivity is treated as non-sensitive is UNVERIFIED (the defaulting code was not found); the dashboard relies on it for readers.
- **Not for reader, for reference:** `Read`, `Copy`, `Kubeconfig` are admin; `EtcdSnapshot` is admin, operator or etcd-backup; service start/stop/restart and `Reboot` are admin or operator.

### 7. Lifecycle

- **Close:** `func (c *Client) Close() error` closes the single `*grpc.ClientConn`. `func (c *Client) Conn() *grpc.ClientConn` exposes it. VERIFIED (probe, `M/client/client.go:190`).
- **Concurrent reuse:** one `*Client` is used from many goroutines by `multiplex.Unary` and `multiplex.Streaming` and by talosctl's `ClientFactory` (`T/cmd/talosctl/pkg/talos/global/factory.go`: one client, `WithNode` per call). VERIFIED by that usage. The plan should be one client per talosconfig context, with the node chosen per call.
- **Timeouts:**
  - `New` does not dial. OBSERVED: state `IDLE`, `err=nil` with nothing listening. A dead endpoint or node only shows up on the first call.
  - The only bound is the per-call context: `context.WithTimeout(client.WithNode(ctx, node), d)`. Classify errors with `client.StatusCode(err)` (`DeadlineExceeded`, `Unavailable`, `Canceled`, `PermissionDenied`, `Unimplemented`).
  - Dial options are passed through `client.WithGRPCDialOptions(...)`. The companion program compiles `grpc.WithConnectParams(grpc.ConnectParams{Backoff: backoff.Config{...}, MinConnectTimeout: ...})` and `grpc.WithKeepaliveParams(keepalive.ClientParameters{Time, Timeout})`.
  - Built-in defaults (VERIFIED, `M/client/options.go`, `connection.go`): `WithDefaultGRPCDialOptions()` adds `grpc.WithContextDialer(dialer.DynamicProxyDialer)`, and the client always sets `grpc.MaxCallRecvMsgSize(32 MiB)`. No keepalive and no timeout are set by default.
  - UNVERIFIED (gRPC behaviour, not read from source): how long opening a stream blocks against a hung node. Plan for a cancellable ctx that is cancelled by a timer unless the first `Recv` returns in time, and test it.

### 8. Integration test setup (not run)

From `talosctl cluster create --help` on v1.9.5. VERIFIED (help text only).

- **Smallest Docker cluster** (the defaults already give one control plane and one worker):
  `talosctl cluster create --name skopos-it --talosconfig /path/to/it-talosconfig --skip-kubeconfig`
- **Relevant flags and defaults:**

  | Flag | Default |
  |---|---|
  | `--provisioner` | "docker" |
  | `--name` | "talos-default" |
  | `--controlplanes` | 1 |
  | `--workers` | 1 |
  | `--memory` (MB, each control plane) | 2048 |
  | `--memory-workers` (MB) | 2048 |
  | `--cpus`, `--cpus-workers` | "2.0" |
  | `--image` | "ghcr.io/siderolabs/talos:v1.9.5" |
  | `--kubernetes-version` | "1.32.3" |
  | `--cidr` | "10.5.0.0/24" |
  | `--wait` | true |
  | `--wait-timeout` | 20m0s |
  | `--state` | `$HOME/.talos/clusters` (the help prints the expanded home directory) |
  | `--talosconfig` | `TALOSCONFIG` if set, otherwise `$HOME/.talos/config` |

  Also available: `--skip-kubeconfig`, `--docker-host-ip` (default "0.0.0.0"), `-p/--exposed-ports`, `--docker-disable-ipv6`, `--with-kubespan`.
- **Where the talosconfig goes:** the `--talosconfig` path.
  - In the 1.14.7 source the generated config is merged into the existing file with `Config.Merge`, whose doc says "Current context is overridden from passed in config" (`T/cmd/talosctl/cmd/mgmt/cluster/create/create_dev.go:97`).
  - For v1.9.5, the merge behaviour and the resulting context name are UNVERIFIED (the 1.9.5 source was not read).
  - Pass an explicit `--talosconfig`, or the user's `~/.talos/config` and current context get modified.
- **Destroy:** `talosctl cluster destroy --name skopos-it`. Flags: `-f/--force`, `--provisioner` (default "docker"), `--state`.
- **Needs:** Docker, the Talos image above, and about 4 GB of container memory limit (2 × 2048 MB), 2.0 CPU share each. The Kubernetes images pulled inside the nodes and the total disk needed are UNVERIFIED.
- The 1.14 CLI differs: its source has a `talosconfig-destination` flag in `create/cmd.go`. Pin test scripts to the talosctl version.

## Surprising or risky for the design

1. **`clientconfig.Open` writes to disk.** It creates a missing file and its parent directory, and so do `client.WithConfigFromFile` and `client.WithDefaultConfig`. A read-only console should use `os.ReadFile` + `clientconfig.FromBytes` and treat `io.EOF` as "empty".
2. **`Contexts()` cannot report failure.** A missing, unreadable or invalid file has to surface somewhere, and the interface has no error return. This is the carry-over "Reader lifecycle" point.
3. **Go version and dependency weight.** v1.14.7 needs Go ≥ 1.26.5; with 1.26.2 it builds only through the automatic toolchain download, and `go.mod` becomes `go 1.26.5`. The project goes from 0 to 164 modules in the graph (47 compiled), and a trivial binary is about 44 MB unstripped.
4. **`client.WithNodes` is deprecated in 1.14, and so is `common.Metadata`** (removal "v2.0"). Use `WithNode` with client-side fan-out (`client/multiplex`). COSI never supported multi-node calls. This also gives per-node errors and per-node timeouts, which suits `Cluster()` returning partial results.
5. **Kubelet version for `os:reader`.** `KubeletStatus` exists only on Talos ≥ 1.14 and `KubeletSpec` is admin-only. On v1.9 clusters with a reader cert the only route found is the kubelet container image from `Containers("system")`, which needs confirming on a real node. `Node.KubeletVersion` is rightly `omitempty`.
6. **`CPUUsage` needs two samples.** Either `Cluster()` and `Node()` block for a sampling interval, or the reader keeps a per-node cache of the previous `SystemStat`. With the 30 s COSI `perf.CPU` resource the first request after start still has no ratio.
7. **`Mount.Filesystem` cannot come from the `Mounts` RPC**; its `Filesystem` field is the source device. The fs type comes from COSI and must be joined by target. `block.MountStatus` is ≥ 1.10; on 1.8 and 1.9 use `runtime.MountStatus`, whose coverage was not determined. `Mounts` also returns pseudo-filesystems, so it needs filtering.
8. **`Disk.Type` is not a field of the COSI resource.** It is derived from `Transport`, `Rotational` and `CDROM`. The legacy `Disks` RPC still works on 1.14.7 and returns the type directly, but its talosctl command is already removed.
9. **`Etcd()` is a fan-out.** Leader and DB size are per member, so it needs `EtcdStatus` on every control plane node plus a join to the member list by ID. `EtcdMember.Error` fits per-node failures. Worker nodes cannot answer etcd calls.
10. **`Cluster.Name`:** `cluster.Info.ClusterName` exists as a resource, but whether old servers populate it is unverified. Fall back to the context name.
11. **Stable node identifier (carry-over).** `Member` gives ID, `Hostname`, `NodeID` and `Addresses`, but with discovery disabled there are no members at all; only the talosconfig `nodes` and `endpoints` strings remain. The always-available identifier is the address string used for `WithNode`, so `{node}` should probably be that and not the hostname.
12. **Unknown context gives a misleading error.** `client.New` with a bad context name returns "failed to determine endpoints". Validate names in Skopos and map to `ErrNotFound` there. The same goes for service ids in `Logs`, which the server does not validate against the service list.
13. **Log replay (carry-over) is partly solvable.** `Logs` has `tailLines int32` (N ≥ 0 gives last N then follow), so the `Reader.Logs` signature could gain a tail parameter. `Dmesg` only has a boolean "skip existing buffer". Neither has a "since".
14. **Stream lifecycle.** Closing the `ReadStream` reader does not cancel the RPC, so the implementation must return a `ReadCloser` whose `Close` cancels a derived context. `New` never dials, so stream opening needs its own bound (carry-over "timeout when opening a stream"). The exact gRPC blocking behaviour is unverified.
15. **Endpoints that cannot forward.** Calls with `WithNode` to another node fail with `PermissionDenied "no request forwarding"` when apid has no remote backend. That must not be read as an RBAC problem.
16. **Hardware data may be absent.** `SystemInformation` and `Processor` are SMBIOS-based; expect empty `Hardware` in the Docker integration cluster (unverified) and fall back to `CPUInfo` for model and count. `CPUCores` then needs a definition: logical CPUs (`len(CpuInfo)`) or physical cores.
17. **Small mapping traps.**
    - Stage "shutting down" contains a space.
    - `machine.Type` can be "init" or "unknown", outside the two `Role*` constants.
    - `MemInfo` is in kB.
    - A zero `Gateway` or `Destination` prints as "invalid IP" / "invalid Prefix" unless checked with `IsValid()`.
    - Service `State` is capitalised ("Running").
    - Health needs a nil check plus the `Unknown` flag.
