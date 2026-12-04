// Package broker provides a small pub/sub hub keyed by named streams,
// used by the sibling turbo package to fan Turbo Streams payloads out
// to connected clients. The [Broker] interface abstracts the backend
// so the single-process default and other implementations (such as
// turbo/redisbroker) can be swapped without touching call sites.
//
// This package lives under internal/ and is not part of the public
// API; callers should reach it through the aliases exported from the
// turbo package (StreamBroker, StreamSubscription, NewStreamBroker,
// NewStreamSubscription).
package broker
