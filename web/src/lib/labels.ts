import type { Role } from "../api/types";
import { t } from "../i18n/en";

/** The display name of a node role. */
export const roleLabel = (role: Role) => (role === "controlplane" ? t.fleet.roleControlPlane : t.fleet.roleWorker);
