package live

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func bareReader() *Reader {
	return &Reader{
		discovered:  map[string]discovery{},
		discovering: map[string]*discoveryCall{},
		cpu:         map[nodeKey]cpuEntry{},
		kubelet:     map[nodeKey]kubeletEntry{},
	}
}

func TestCachedNodesSharesOneFetchBetweenConcurrentCallers(t *testing.T) {
	r := bareReader()
	var fetches atomic.Int32
	release := make(chan struct{})
	fetch := func(context.Context) ([]nodeRef, error) {
		fetches.Add(1)
		<-release
		return []nodeRef{{ID: "10.0.0.1"}}, nil
	}

	const callers = 8
	var wg sync.WaitGroup
	for range callers {
		wg.Go(func() {
			refs, err := r.cachedNodes(context.Background(), "prod", fetch)
			if err != nil || len(refs) != 1 {
				t.Errorf("got %v, %v", refs, err)
			}
		})
	}
	// Let every caller reach the fetch or the wait before the fetch returns.
	for fetches.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()

	if got := fetches.Load(); got != 1 {
		t.Fatalf("%d fetches, want 1", got)
	}
	// And the result is cached.
	if _, err := r.cachedNodes(context.Background(), "prod", fetch); err != nil || fetches.Load() != 1 {
		t.Fatalf("cached call: err %v, %d fetches", err, fetches.Load())
	}
	// Another context has its own list.
	release = make(chan struct{})
	close(release)
	if _, err := r.cachedNodes(context.Background(), "staging", fetch); err != nil || fetches.Load() != 2 {
		t.Fatalf("other context: err %v, %d fetches", err, fetches.Load())
	}
}

func TestCachedNodesWaiterRespectsItsOwnContext(t *testing.T) {
	r := bareReader()
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	go r.cachedNodes(context.Background(), "prod", func(context.Context) ([]nodeRef, error) {
		close(started)
		<-release
		return nil, nil
	})
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := r.cachedNodes(ctx, "prod", func(context.Context) ([]nodeRef, error) {
		t.Error("the waiter made its own fetch")
		return nil, nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want the waiter's own deadline", err)
	}
}

// The fetch runs under the first caller's context. When that caller goes
// away, the ones waiting must not fail with its cancellation.
func TestCachedNodesWaiterRetriesWhenTheFetchingCallerWasCancelled(t *testing.T) {
	r := bareReader()
	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	started := make(chan struct{})
	go r.cachedNodes(leaderCtx, "prod", func(ctx context.Context) ([]nodeRef, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	})
	<-started

	done := make(chan error, 1)
	go func() {
		refs, err := r.cachedNodes(context.Background(), "prod", func(context.Context) ([]nodeRef, error) {
			return []nodeRef{{ID: "10.0.0.1"}}, nil
		})
		if err == nil && len(refs) != 1 {
			err = errors.New("no nodes")
		}
		done <- err
	}()
	time.Sleep(20 * time.Millisecond) // let it start waiting
	cancelLeader()
	if err := <-done; err != nil {
		t.Fatalf("waiter got %v", err)
	}
}

func TestCachedNodesDoesNotCacheAFailure(t *testing.T) {
	r := bareReader()
	boom := errors.New("boom")
	if _, err := r.cachedNodes(context.Background(), "prod", func(context.Context) ([]nodeRef, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
	refs, err := r.cachedNodes(context.Background(), "prod", func(context.Context) ([]nodeRef, error) {
		return []nodeRef{{ID: "a"}}, nil
	})
	if err != nil || len(refs) != 1 {
		t.Fatalf("got %v, %v", refs, err)
	}
}

func TestKubeletVersionCacheKeepsAnswersForFiveMinutes(t *testing.T) {
	r := bareReader()
	key := nodeKey{"prod", "10.0.0.1"}
	now := time.Now()

	if _, ok := r.cachedKubelet(key, now); ok {
		t.Fatal("empty cache answered")
	}
	r.storeKubelet(key, "", now)
	if _, ok := r.cachedKubelet(key, now); ok {
		t.Fatal(`"" (not known) was cached`)
	}
	r.storeKubelet(key, "v1.32.3", now)
	if got, ok := r.cachedKubelet(key, now.Add(4*time.Minute)); !ok || got != "v1.32.3" {
		t.Fatalf("after 4 minutes: %q, %v", got, ok)
	}
	if _, ok := r.cachedKubelet(key, now.Add(5*time.Minute)); ok {
		t.Fatal("still cached after 5 minutes")
	}
	if _, ok := r.cachedKubelet(nodeKey{"prod", "10.0.0.2"}, now); ok {
		t.Fatal("another node answered from this node's entry")
	}
}
