# Skopos

**A web console for Talos Linux.** Point it at your `talosconfig` and see the
whole fleet of nodes in one place: versions, health, services, logs, network,
disks and etcd.

> **Status: early development.** Skopos connects to a real cluster through
> your `talosconfig` and shows the fleet, each node and etcd. It has not had a
> release yet. See the [roadmap](#roadmap).

*Skopos* (σκοπός) is Greek for "watcher" or "lookout".

## Why

`talosctl dashboard` is great, but it is a terminal UI that shows one node at
a time. Skopos aims to be the fleet view: a single binary you run on your
machine, with nothing to install in the cluster and no configuration beyond
the `talosconfig` you already have.

## Design principles

- **Read-only first.** v1 changes nothing in your cluster. There are no
  reboot, upgrade or apply-config buttons.
- **No secrets on screen.** The machine config contains CA keys and tokens.
  Skopos never reads or displays it.
- **Local by default.** The server listens on `127.0.0.1`, rejects requests
  with an unexpected `Host` or `Origin` header, and serves a real cluster only
  to whoever holds the access token it prints at start.
- **One binary.** The UI is embedded in the Go binary. The only
  third-party dependency is the official Talos client.

## Try it

Requires Go 1.26.5 or newer and Node.js 20 or newer.

```sh
git clone https://github.com/pagottoo/skopos.git
cd skopos
make build
./bin/skopos
```

Skopos prints the URL to open. It reads the same `talosconfig` as `talosctl`
(`$TALOSCONFIG`, then `~/.talos/config`) and never writes to it.

The URL carries an access token that is new on every start, so other users
and programs on the same machine cannot open your cluster through Skopos.
After the first visit the browser keeps a session cookie; a bookmark of the
plain address stops working when Skopos is restarted.

```sh
./bin/skopos --talosconfig ./my-talosconfig --context prod   # a specific file and context
./bin/skopos --demo                                          # a fictional cluster, no credentials needed
```

A credential with the `os:reader` role is enough. Skopos only listens on your
own machine: with a real cluster it refuses any other address, because it has
no login yet.

## API

All routes are `GET` and return JSON, except the two streams, which are
Server-Sent Events whose `data` is a JSON string.

```
/api/v1/session
/api/v1/contexts
/api/v1/contexts/{ctx}/cluster
/api/v1/contexts/{ctx}/etcd
/api/v1/contexts/{ctx}/nodes/{node}
/api/v1/contexts/{ctx}/nodes/{node}/services
/api/v1/contexts/{ctx}/nodes/{node}/network
/api/v1/contexts/{ctx}/nodes/{node}/disks
/api/v1/contexts/{ctx}/nodes/{node}/logs/{service}   (stream)
/api/v1/contexts/{ctx}/nodes/{node}/dmesg            (stream)
```

The API is not stable yet and may change before the first release.

## Roadmap

- [x] Backend API with demo mode
- [x] Connect to a real cluster through `talosconfig`
- [x] Web UI: fleet view, node detail, etcd
- [ ] First release: binaries, Homebrew, Docker image
- [ ] Deployed mode: run in the cluster with read-only credentials, behind a
      login proxy
- [ ] Safe actions (reboot, service restart), then full management

## Development

```sh
make dev     # run with demo data
make test    # unit tests with the race detector
make integration   # run the reader against a real Talos cluster in Docker
make lint    # go vet and gofmt check
make build   # build bin/skopos
```

The design is documented in
[`docs/superpowers/specs/2026-11-28-skopos-design.md`](docs/superpowers/specs/2026-11-28-skopos-design.md).
If you work with an AI coding tool, [`AGENTS.md`](AGENTS.md) has the rules it
should follow. A contributing guide will come with the first release; until
then, issues and discussion are welcome.

## License

[Apache-2.0](LICENSE).

Skopos is an independent project. It is not affiliated with or endorsed by
Sidero Labs. "Talos Linux" is a trademark of Sidero Labs, Inc.
