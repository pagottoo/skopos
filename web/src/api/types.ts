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
