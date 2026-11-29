Modal confirmation for disruptive Talos operations: reboot, shutdown, reset, upgrade, remove etcd member, apply config with reboot.

**Consumer provides:** `open`, `title` (action + target: "Reset node wk-02"), `description` (what happens, reversibility), `confirmText` (the node/cluster name the user must type — required for reset, wipe, etcd member removal and cluster-wide actions), `confirmLabel` (repeat the verb), `tone`, extra `children` (Alerts, options), `onConfirm`, `onCancel`.

- Reboot/shutdown of a single worker: no typing; control plane or anything destructive: typing required.
- Mention quorum impact when the target is a control plane.
