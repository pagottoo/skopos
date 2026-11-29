Horizontal usage bar for CPU, memory and Talos partitions (STATE, EPHEMERAL).

**Consumer provides:** `label`, `value`, `max` (default 100), `display` (e.g. "21.1 / 32 GiB"), `thresholds` (default warn 75, danger 90).

- Fill goes ok → warn → danger by threshold; the number is always printed next to it.
- For a progress bar (upgrade phases), pass thresholds above 100 to keep it ok-toned.
