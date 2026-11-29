package live

import (
	"context"
	"fmt"
	"io"
	"slices"

	"github.com/siderolabs/talos/pkg/machinery/api/common"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/constants"

	"github.com/pagottoo/skopos/internal/talos"
)

// logTailLines is how much history a log stream starts with before following.
// Without it every connection, and every reconnection, replays the service's
// whole log.
const logTailLines = 500

// cancelOnClose is a stream reader whose Close also cancels the RPC behind
// it. Closing the reader alone leaves the RPC running until its next write.
type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (s cancelOnClose) Close() error {
	s.cancel()
	return s.ReadCloser.Close()
}

// openStream opens a stream on a node. There is no timeout on it: the caller
// has just had an answer from the node, and the stream lives until ctx is
// cancelled or the returned reader is closed.
func openStream(ctx context.Context, nodeID string, open func(context.Context) (client.MachineStream, error)) (io.ReadCloser, error) {
	streamCtx, cancel := context.WithCancel(client.WithNode(ctx, nodeID))
	stream, err := open(streamCtx)
	if err != nil {
		cancel()
		return nil, rpcErr(ctx, err)
	}
	reader, err := client.ReadStream(stream)
	if err != nil {
		cancel()
		return nil, rpcErr(ctx, err)
	}
	return cancelOnClose{reader, cancel}, nil
}

func (r *Reader) Logs(ctx context.Context, contextName, node, service string) (io.ReadCloser, error) {
	c, checkCtx, cancel, err := r.onNode(ctx, contextName, node)
	if err != nil {
		return nil, err
	}
	// Talos opens a log by name without checking that the service exists, so
	// it is checked here. The call also proves the node answers.
	list, err := services(checkCtx, c)
	cancel()
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(list, func(s talos.Service) bool { return s.ID == service }) {
		return nil, fmt.Errorf("service %q: %w", service, talos.ErrNotFound)
	}

	return openStream(ctx, node, func(ctx context.Context) (client.MachineStream, error) {
		return c.Logs(ctx, constants.SystemContainerdNamespace, common.ContainerDriver_CONTAINERD, service, true, logTailLines)
	})
}

func (r *Reader) Dmesg(ctx context.Context, contextName, node string) (io.ReadCloser, error) {
	c, checkCtx, cancel, err := r.onNode(ctx, contextName, node)
	if err != nil {
		return nil, err
	}
	// Prove the node answers before opening a stream nothing bounds.
	_, err = c.Version(checkCtx)
	err = rpcErr(checkCtx, err)
	cancel()
	if err != nil {
		return nil, err
	}

	// Follow, starting with the existing buffer: the API has no way to ask
	// for only its last lines.
	return openStream(ctx, node, func(ctx context.Context) (client.MachineStream, error) {
		return c.Dmesg(ctx, true, false)
	})
}
