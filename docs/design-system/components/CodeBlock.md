Read-only YAML/text viewer with line numbers and copy, for machine config, patches and CLI snippets.

**Consumer provides:** `code`, `filename`, `language` (yaml|text), `maxHeight`.

- Redact secrets server-side before sending (`token`, `ca.key`, `secretboxEncryptionSecret`…), show `"••••••••"`.
- For editing, use CodeMirror 6 with the same colors: keys `beacon-text`, strings `ok`, numbers/bools `info`, comments `ink-300` italic.
