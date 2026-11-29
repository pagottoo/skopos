package live

import (
	"context"
	"errors"
	"fmt"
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

// discoveryTimeout bounds the calls that come before the per-node ones: the
// member list and the cluster name. It is shorter than nodeTimeout because
// the two add up: discovery on a cold cache followed by a node that does not
// answer must stay below the handler's 10 seconds (3 + 5), or the partial
// result is lost to a 504.
const discoveryTimeout = 3 * time.Second

// etcdTimeout bounds each etcd call (member list, status, alarms). The etcd
// page makes them in two rounds after discovery, so with nodeTimeout a
// control plane node that hangs would cost 5 + 5 seconds and the request
// would end in a 504 instead of showing the healthy members and one error
// row. With 3 seconds the worst case is 3 (discovery) + 3 + 3.
const etcdTimeout = 3 * time.Second

// discoveryTTL is how long a discovered node list is reused. Every request
// resolves its node through that list, so without a cache each one would
// start with a discovery call.
const discoveryTTL = 10 * time.Second

// Reader implements talos.Reader with one Talos client per talosconfig
// context, created on first use. It is safe for concurrent use.
type Reader struct {
	cfg            *clientconfig.Config
	names          []string // usable context names, sorted
	skipped        []string // contexts left out, sorted; see SkippedContexts
	defaultContext string

	mu          sync.Mutex // guards the maps below; never held across a network call
	clients     map[string]*client.Client
	discovered  map[string]discovery
	discovering map[string]*discoveryCall // member-list calls in flight, per context
	cpu         map[nodeKey]cpuEntry      // last CPU measurement per node
	kubelet     map[nodeKey]kubeletEntry  // kubelet versions read from the image list
}

type nodeKey struct{ contextName, nodeID string }

const omniUnsupported = "Omni (SideroV1) authentication, which Skopos does not support yet"

// New loads the talosconfig at path. defaultContext overrides the file's
// current context when it is not empty.
//
// Contexts that use Omni (SideroV1) authentication are left out, and listed
// by SkippedContexts: on its first call the Talos client would write key
// files under ~/.talos/keys and open a browser to log in, and this package
// never writes to disk. No client is ever created for them.
func New(path, defaultContext string) (*Reader, error) {
	cfg, err := loadConfig(path)
	if err != nil {
		return nil, err
	}
	names, skipped := splitContexts(cfg.Contexts)

	switch {
	case defaultContext != "" && slices.Contains(skipped, defaultContext):
		return nil, fmt.Errorf("context %q uses %s", defaultContext, omniUnsupported)
	case len(names) == 0:
		return nil, fmt.Errorf("every context in talosconfig %s uses %s", path, omniUnsupported)
	case defaultContext != "":
		if !slices.Contains(names, defaultContext) {
			return nil, fmt.Errorf("context %q is not in talosconfig %s (available: %s)", defaultContext, path, strings.Join(names, ", "))
		}
	case slices.Contains(names, cfg.Context):
		defaultContext = cfg.Context
	default:
		defaultContext = names[0]
	}

	r := &Reader{
		cfg:            cfg,
		names:          names,
		skipped:        skipped,
		defaultContext: defaultContext,
		clients:        map[string]*client.Client{},
		discovered:     map[string]discovery{},
		discovering:    map[string]*discoveryCall{},
		cpu:            map[nodeKey]cpuEntry{},
		kubelet:        map[nodeKey]kubeletEntry{},
	}
	// Creating a client does not dial, but it parses the endpoints and the
	// credentials: what is wrong with them is a startup error for the context
	// the UI opens first, not a failure of the first request.
	if _, err := r.clientFor(defaultContext); err != nil {
		return nil, fmt.Errorf("talosconfig %s: %w", path, err)
	}
	return r, nil
}

// splitContexts sorts the context names into the usable ones and the ones
// left out for their authentication method. Neither result is nil.
func splitContexts(contexts map[string]*clientconfig.Context) (usable, skipped []string) {
	usable, skipped = []string{}, []string{}
	for name, c := range contexts {
		if c.Auth.SideroV1 != nil {
			skipped = append(skipped, name)
		} else {
			usable = append(usable, name)
		}
	}
	slices.Sort(usable)
	slices.Sort(skipped)
	return usable, skipped
}

// SkippedContexts returns the contexts of the talosconfig that New left out
// because they use Omni (SideroV1) authentication, sorted.
func (r *Reader) SkippedContexts() []string {
	return slices.Clone(r.skipped)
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
	// endpoints", so the name is checked here. This is also what keeps a
	// client from being created for a skipped (Omni) context.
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

// isUnsupportedType reports whether a resource call failed because the node's
// Talos version does not have that resource type. Talos answers this with
// PermissionDenied, like a real refusal; only the message tells them apart.
func isUnsupportedType(err error) bool {
	return client.StatusCode(err) == codes.PermissionDenied && strings.Contains(err.Error(), "is not supported")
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
