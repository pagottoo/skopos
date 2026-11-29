package live

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/siderolabs/talos/pkg/machinery/client"
	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
	"google.golang.org/grpc/codes"

	"github.com/pagottoo/skopos/internal/talos"
)

// nodeTimeout bounds everything asked of one node. It is below the HTTP
// handler's 10 seconds, so a dead node costs one error in a partial result
// instead of a 504 for the whole response.
const nodeTimeout = 5 * time.Second

// discoveryTTL is how long a discovered node list is reused. Every request
// resolves its node through that list, so without a cache each one would
// start with a discovery call.
const discoveryTTL = 10 * time.Second

// Reader implements talos.Reader with one Talos client per talosconfig
// context, created on first use. It is safe for concurrent use.
type Reader struct {
	cfg            *clientconfig.Config
	names          []string // usable context names, sorted
	defaultContext string

	mu         sync.Mutex // guards the maps below; never held across a network call
	clients    map[string]*client.Client
	discovered map[string]discovery
	cpu        map[cpuKey]cpuSample // previous CPU sample per node
}

type cpuKey struct{ contextName, nodeID string }

// New loads the talosconfig at path. defaultContext overrides the file's
// current context when it is not empty.
func New(path, defaultContext string) (*Reader, error) {
	cfg, err := loadConfig(path)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(cfg.Contexts))
	for name, c := range cfg.Contexts {
		if c != nil { // "name: ~" in the file
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("talosconfig %s has no contexts", path)
	}
	slices.Sort(names)

	switch {
	case defaultContext != "":
		if !slices.Contains(names, defaultContext) {
			return nil, fmt.Errorf("context %q is not in talosconfig %s (available: %s)", defaultContext, path, strings.Join(names, ", "))
		}
	case slices.Contains(names, cfg.Context):
		defaultContext = cfg.Context
	default:
		defaultContext = names[0]
	}

	return &Reader{
		cfg:            cfg,
		names:          names,
		defaultContext: defaultContext,
		clients:        map[string]*client.Client{},
		discovered:     map[string]discovery{},
		cpu:            map[cpuKey]cpuSample{},
	}, nil
}

// Close closes every client. It is safe to call more than once.
func (r *Reader) Close() error {
	r.mu.Lock()
	clients := r.clients
	r.clients = map[string]*client.Client{}
	r.mu.Unlock()

	var errs []error
	for _, c := range clients {
		errs = append(errs, c.Close())
	}
	return errors.Join(errs...)
}

func (r *Reader) Contexts() talos.ContextList {
	return talos.ContextList{Names: slices.Clone(r.names), Default: r.defaultContext}
}

// clientFor returns the shared client of a context. Creating a client does
// not dial, so this never touches the network.
func (r *Reader) clientFor(contextName string) (*client.Client, error) {
	// client.New reports an unknown context as "failed to determine
	// endpoints", so the name is checked here.
	if !slices.Contains(r.names, contextName) {
		return nil, fmt.Errorf("context %q: %w", contextName, talos.ErrNotFound)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok := r.clients[contextName]; ok {
		return c, nil
	}
	c, err := client.New(context.Background(),
		client.WithConfig(r.cfg),
		client.WithContextName(contextName),
		// As talosctl does: honours a proxy from the environment.
		client.WithDefaultGRPCDialOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("context %q: %w", contextName, err)
	}
	r.clients[contextName] = c
	return c, nil
}

// rpcErr tidies an error from a Talos call made with ctx.
func rpcErr(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	// apid answers this when it has no way to reach other nodes. It is not a
	// problem with the user's role, although the code says so.
	if client.StatusCode(err) == codes.PermissionDenied && strings.Contains(err.Error(), "no request forwarding") {
		return errors.New("the Talos endpoint cannot forward requests to other nodes; point the talosconfig endpoints at a control plane node")
	}
	// A gRPC status error does not match context.Canceled or
	// context.DeadlineExceeded with errors.Is; callers tell a client that
	// went away and a timeout from other failures that way.
	if ctxErr := ctx.Err(); ctxErr != nil && !errors.Is(err, ctxErr) {
		return fmt.Errorf("%w: %v", ctxErr, err)
	}
	return err
}

// errEmptyResponse is returned when a Talos call succeeds with no message.
var errEmptyResponse = errors.New("empty response from Talos")

// first returns the single message of a response for one node.
func first[T any](messages []T) (T, error) {
	if len(messages) == 0 {
		var zero T
		return zero, errEmptyResponse
	}
	return messages[0], nil
}

func (r *Reader) Cluster(ctx context.Context, contextName string) (talos.Cluster, error) {
	if _, err := r.clientFor(contextName); err != nil {
		return talos.Cluster{}, err
	}
	return talos.Cluster{}, errors.New("not implemented")
}

func (r *Reader) Etcd(ctx context.Context, contextName string) (talos.Etcd, error) {
	if _, err := r.clientFor(contextName); err != nil {
		return talos.Etcd{}, err
	}
	return talos.Etcd{}, errors.New("not implemented")
}

func (r *Reader) Node(ctx context.Context, contextName, node string) (talos.NodeOverview, error) {
	if _, err := r.clientFor(contextName); err != nil {
		return talos.NodeOverview{}, err
	}
	return talos.NodeOverview{}, errors.New("not implemented")
}

func (r *Reader) Services(ctx context.Context, contextName, node string) ([]talos.Service, error) {
	if _, err := r.clientFor(contextName); err != nil {
		return nil, err
	}
	return nil, errors.New("not implemented")
}

func (r *Reader) Network(ctx context.Context, contextName, node string) (talos.Network, error) {
	if _, err := r.clientFor(contextName); err != nil {
		return talos.Network{}, err
	}
	return talos.Network{}, errors.New("not implemented")
}

func (r *Reader) Disks(ctx context.Context, contextName, node string) (talos.Disks, error) {
	if _, err := r.clientFor(contextName); err != nil {
		return talos.Disks{}, err
	}
	return talos.Disks{}, errors.New("not implemented")
}

func (r *Reader) Logs(ctx context.Context, contextName, node, service string) (io.ReadCloser, error) {
	if _, err := r.clientFor(contextName); err != nil {
		return nil, err
	}
	return nil, errors.New("not implemented")
}

func (r *Reader) Dmesg(ctx context.Context, contextName, node string) (io.ReadCloser, error) {
	if _, err := r.clientFor(contextName); err != nil {
		return nil, err
	}
	return nil, errors.New("not implemented")
}
