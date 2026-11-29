#!/usr/bin/env bash
# Creates a small Talos cluster in Docker, runs the live reader's integration
# tests against it, and destroys it. Uses its own talosconfig and never
# touches ~/.talos/config.
#
#   hack/integration.sh           create, test, destroy
#   KEEP=1 hack/integration.sh    leave the cluster running and print how to use it
set -euo pipefail

NAME=skopos-it
WORK=$(mktemp -d)
export SKOPOS_IT_TALOSCONFIG="$WORK/talosconfig"

# talosctl talks to Docker directly and ignores Docker contexts, so with
# Docker Desktop (whose socket is not /var/run/docker.sock) it needs to be
# told where the daemon the docker command uses is.
if [ -z "${DOCKER_HOST:-}" ]; then
  DOCKER_HOST=$(docker context inspect --format '{{.Endpoints.docker.Host}}')
  export DOCKER_HOST
fi

cleanup() {
  if [ -n "${KEEP:-}" ]; then
    echo "Cluster kept. Use it with:"
    echo "  ./bin/skopos --talosconfig $SKOPOS_IT_TALOSCONFIG"
    echo "Destroy it with:"
    echo "  talosctl cluster destroy --name $NAME"
    return
  fi
  talosctl cluster destroy --name "$NAME" || true
  rm -rf "$WORK"
}
trap cleanup EXIT

# The user's own talosconfig is only ever checksummed here, to prove that
# talosctl left it alone: a talosctl that does not honour --talosconfig would
# merge the test cluster's context into it.
USER_CONFIG="$HOME/.talos/config"
user_config_sum() {
  if [ -e "$USER_CONFIG" ]; then
    shasum "$USER_CONFIG" | cut -d' ' -f1
  else
    echo absent
  fi
}
USER_CONFIG_BEFORE=$(user_config_sum)

talosctl cluster create \
  --name "$NAME" \
  --talosconfig "$SKOPOS_IT_TALOSCONFIG" \
  --skip-kubeconfig \
  --wait-timeout 15m

if [ ! -s "$SKOPOS_IT_TALOSCONFIG" ]; then
  echo "integration: talosctl did not write the cluster's talosconfig to $SKOPOS_IT_TALOSCONFIG;" >&2
  echo "integration: this talosctl may not honour --talosconfig. Nothing was tested." >&2
  exit 1
fi
if [ "$(user_config_sum)" != "$USER_CONFIG_BEFORE" ]; then
  echo "integration: talosctl CHANGED $USER_CONFIG while creating the test cluster" >&2
  echo "integration: (checksum before: $USER_CONFIG_BEFORE, now: $(user_config_sum))." >&2
  echo "integration: Remove the '$NAME' context from it by hand. Nothing was tested." >&2
  exit 1
fi

go test -tags integration -count=1 -v -run Integration ./internal/talos/live/
