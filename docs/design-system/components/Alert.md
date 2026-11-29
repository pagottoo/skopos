Inline, page-level messages about the current cluster/node state.

**Consumer provides:** `tone` (info/ok/warn/danger), `title`, body text, optional `actions` (one `sm` button).

- Place right under the PageHeader. Max two per page; group the rest into an events list.
- Title says what is wrong (*wk-02 is NotReady*); body says the evidence and the consequence.
- `danger` uses role=alert; others role=status. For transient confirmations use a toast, not an Alert.
