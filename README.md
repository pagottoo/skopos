# Skopos

**A web console for Talos Linux.** Point it at your `talosconfig` and see the
whole fleet of nodes in one place: versions, health, services, logs, network,
disks and etcd.

> **Status: early development.** The backend API is implemented and runs
> against built-in demo data. It does not connect to a real cluster yet, and
> the web UI is not built. See the [roadmap](#roadmap).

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
- **Local by default.** The server listens on `127.0.0.1` and rejects requests
  with an unexpected `Host` or `Origin` header.
- **One binary.** The UI is embedded in the Go binary. The backend currently
  has no third-party dependencies.

## Try it

Requires Go 1.26 or newer.

```sh
git clone https://github.com/pagottoo/skopos.git
cd skopos
make build
./bin/skopos --demo
```

Then query the API, which serves a fictional five-node cluster:

```sh
curl http://127.0.0.1:8080/api/v1/contexts/demo/cluster
curl http://127.0.0.1:8080/api/v1/contexts/demo/nodes/cp-1/services
curl -N http://127.0.0.1:8080/api/v1/contexts/demo/nodes/cp-1/logs/kubelet
```

`http://127.0.0.1:8080/` shows a placeholder page until the UI lands.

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
- [ ] Connect to a real cluster through `talosconfig`
- [ ] Web UI: fleet view, node detail, etcd
- [ ] First release: binaries, Homebrew, Docker image
- [ ] Deployed mode: run in the cluster with read-only credentials, behind a
      login proxy
- [ ] Safe actions (reboot, service restart), then full management

## Development

```sh
make dev     # run with demo data
make test    # unit tests with the race detector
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
