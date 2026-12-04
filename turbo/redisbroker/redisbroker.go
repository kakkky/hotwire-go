// Package redisbroker provides a turbo.StreamBroker backed by Redis
// PUB/SUB, so that multiple processes can share the same stream space.
//
// It lives in its own package so that the Redis client is only pulled
// into applications that import it; the turbo package itself depends
// on no Redis code.
package redisbroker

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/redis/go-redis/v9"

	"github.com/kakkky/hotwire-go/turbo"
)

const subscriberBufferSize = 32

type redisBroker struct {
	client redis.UniversalClient
}

// NewStreamBroker returns a turbo.StreamBroker that routes Publish and Subscribe
// through Redis PUB/SUB. The client is used as-is — pass an
// already-configured *redis.Client (or any implementation of
// redis.UniversalClient) so its connection pool and options can be
// shared with the rest of the application. The broker only calls
// Publish and Subscribe on it, so a single-node client, a
// ClusterClient, and a FailoverClient are all acceptable inputs.
//
//	sb := redisbroker.NewStreamBroker(rdb)
//	mux.Handle(turbo.StreamSSEBroadcastPath, turbo.StreamSSEBroadcastHandler(sb))
func NewStreamBroker(client redis.UniversalClient) turbo.StreamBroker {
	return newRedisBroker(client)
}

func newRedisBroker(client redis.UniversalClient) *redisBroker {
	return &redisBroker{client: client}
}

func (b *redisBroker) Publish(ctx context.Context, stream string, payload []byte) error {
	return b.client.Publish(ctx, stream, payload).Err()
}

func (b *redisBroker) Subscribe(ctx context.Context, streams ...string) (*turbo.StreamSubscription, error) {
	if len(streams) == 0 {
		return nil, errors.New("redisbroker: at least one stream required")
	}

	ps := b.client.Subscribe(ctx, streams...)
	if err := ps.Ping(ctx); err != nil {
		_ = ps.Close()
		return nil, err
	}

	ch := make(chan []byte, subscriberBufferSize)

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			_ = ps.Close()
		})
	}
	stopCtxWatch := context.AfterFunc(ctx, unsubscribe)

	// Daemon goroutine: runs until ps is closed (via sub.Close() or ctx cancel).
	go func() {
		for msg := range ps.Channel() {
			select {
			case ch <- []byte(msg.Payload):
			default:
				slog.Warn("redisbroker: dropped payload", "stream", msg.Channel)
			}
		}
	}()

	return turbo.NewStreamSubscription(ch, func() error {
		stopCtxWatch()
		unsubscribe()
		return nil
	}), nil
}
