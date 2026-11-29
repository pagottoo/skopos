export type Session = {
  name: string;
  permissions: string[];
  demo: boolean;
  version: string;
};

export type ContextList = {
  contexts: string[];
  default: string;
};

export type Role = "controlplane" | "worker";

export type Node = {
  /** Identifies the node in API and UI paths. Always set, even when the node is unreachable. */
  id: string;
  hostname: string;
  role: Role;
  addresses: string[];
  talosVersion?: string;
  kubeletVersion?: string;
  stage?: string;
  ready: boolean;
  /** 0 to 1 */
  cpuUsage: number;
  memoryUsedBytes: number;
  memoryTotalBytes: number;
  uptimeSeconds: number;
  /** Set when the node could not be queried; the node's own fields are then empty. */
  error?: string;
};

export type Cluster = {
  name: string;
  nodes: Node[];
};

export type Hardware = {
  manufacturer: string;
  productName: string;
  cpuModel: string;
  cpuCores: number;
};

export type Condition = {
  name: string;
  reason: string;
};

export type NodeOverview = Node & {
  hardware: Hardware;
  unmetConditions: Condition[];
};

export type Service = {
  id: string;
  state: string;
  health: "healthy" | "unhealthy" | "unknown";
};

export type Address = { interface: string; address: string };
export type Link = { name: string; mac: string; mtu: number; up: boolean };
export type Route = { destination: string; gateway: string; interface: string; metric: number };

export type Network = {
  addresses: Address[];
  links: Link[];
  routes: Route[];
};

export type Disk = { device: string; model: string; type: string; sizeBytes: number };

export type Mount = {
  source: string;
  target: string;
  filesystem: string;
  sizeBytes: number;
  availableBytes: number;
};

export type Disks = {
  disks: Disk[];
  mounts: Mount[];
};

export type EtcdMember = {
  hostname: string;
  /** The id of the member's node. */
  nodeId: string;
  id: string;
  leader: boolean;
  learner: boolean;
  dbSizeBytes: number;
  /** Set when the member could not be queried. */
  error?: string;
};

export type Etcd = {
  members: EtcdMember[];
  alarms: string[];
  /** Set when the alarms could not be read; `alarms` is then empty, not "none". */
  alarmsError?: string;
};
