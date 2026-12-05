# hotwire-go

Server-side helpers for building [Hotwire](https://hotwired.dev) apps in Go.

[![CI](https://github.com/kakkky/hotwire-go/actions/workflows/ci.yml/badge.svg)](https://github.com/kakkky/hotwire-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kakkky/hotwire-go.svg)](https://pkg.go.dev/github.com/kakkky/hotwire-go)
[![Go Version](https://img.shields.io/badge/go-%3E%3D1.25-blue)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-green)](./LICENSE)

## Overview

hotwire-go is a small toolkit that lets you build [Hotwire](https://hotwired.dev)
apps in Go. It covers [Turbo](https://turbo.hotwired.dev) (Drive / Frames /
Streams) and [Stimulus](https://stimulus.hotwired.dev), providing Go helpers
that generate the exact HTML tags, attributes, and meta elements each runtime
expects — usable from both `html/template` and
[a-h/templ](https://github.com/a-h/templ) with the same helper API.

- **`turbo` package** — Turbo helpers (Drive / Frames / Streams), an SSE
  handler, and a pluggable stream broker.
- **`stimulus` package** — Stimulus helpers: boot script and data-attribute
  helpers for controllers, actions, targets, values, outlets, and CSS classes.
- **`view` package** — *optional* thin `html/template` renderer that follows
  the layout / partial / page convention. templ users do not need it.

hotwire-go does **not** ship the Turbo or Stimulus JavaScript runtimes itself
(`turbo.ScriptImport()` and `stimulus.ScriptLoad()` emit `<script>` tags that
load them from a CDN) and is **not** a router or web framework.

## Installation

Requires Go 1.26 or newer.

```bash
go get github.com/kakkky/hotwire-go
```

```go
import (
    "github.com/kakkky/hotwire-go/turbo"
    "github.com/kakkky/hotwire-go/stimulus"
    "github.com/kakkky/hotwire-go/view"
)
```

## Features

### Turbo Drive

- CDN `<script>` tag helper (`ScriptImport`)
- Cache-control / view-transition / refresh-method / prefetch meta helpers
- `data-turbo-*` attribute helpers: confirm, submits-with, action, method,
  track, preload, permanent, temporary, disable / enable, and more
- `Redirect` helper that responds with HTTP 303 for Post/Redirect/Get

### Turbo Frames

- `<turbo-frame>` element helper with `src`, `loading`, `target`, `recurse`,
  `autoscroll`, and morph refresh attribute helpers
- Request inspection: `IsFrameRequest`, `FrameID`

### Turbo Streams

- All seven stream actions: `append`, `prepend`, `replace`, `update`,
  `remove`, `before`, `after`, plus `refresh`
- Custom stream actions: `StreamCustomAction` for actions registered on
  `StreamActions` in JavaScript
- Extra stream attribute helpers: `targets`, `request-id`, `method="morph"`
- Response helpers: `IsStreamRequest`, `RequestID`, `StreamHeader`

### Turbo Streams over SSE (broadcasting)

- `StreamBroker` interface with an in-process default and a drop-in Redis
  PUB/SUB backend (`turbo/redisbroker`) for horizontal scaling. The Redis
  client is only pulled into applications that import `turbo/redisbroker`
- `StreamSSEBroadcastHandler` — ready-to-mount `http.Handler` with configurable
  heartbeat interval
- `StreamSSEBroadcastSource` — signed `<turbo-stream-source>` tag helper
- HMAC-SHA256 signed, TTL-scoped subscription tokens
- `StreamSSEBroadcastMiddleware` — per-browser session cookie whose id is baked
  into each token, so a token leaked to another browser cannot be replayed
- `Broadcast` — render multiple `StreamContent` values into a single message
- `StreamSSEWriter` — stream Turbo Streams onto the current response as SSE,
  without a broker or token (authorization is left to the caller)
- `StreamSSESource` — unsigned `<turbo-stream-source>` tag helper pointing at
  an endpoint that streams with `StreamSSEWriter`

### Stimulus

- CDN `<script>` boot helper (`ScriptLoad`) that emits the importmap and
  registers the controller modules you pass in
- Optional package-level `Debug` flag that toggles `Stimulus.debug` in the
  emitted boot script
- Data-attribute helpers covering the full Stimulus reference: controllers,
  actions, action params, targets, values, outlets, and CSS classes

### Templating

- Every helper works with both `html/template` (via `TemplateFuncMap`) and
  [a-h/templ](https://github.com/a-h/templ) (via component / spread-attribute
  syntax)
- `view` package for `html/template`: layout + partials (`_prefix`) + pages,
  lazy `Render(ctx, w)` handles

## Quick look

`html/template`:

```gotemplate
<head>
    {{ turboScriptImport }}
    {{ turboMetaViewTransition }}
</head>
<body>
    {{ turboFrame "posts" }}
        <p>content</p>
    {{ turboFrameEnd }}
    {{ turboStreamSSEBroadcastSource .Ctx "messages" }}
</body>
```

a-h/templ:

```templ
<head>
    @turbo.ScriptImport()
    @turbo.MetaViewTransition()
</head>
<body>
    @turbo.Frame("posts") {
        <p>content</p>
    }
    @turbo.StreamSSEBroadcastSource(ctx, "messages")
</body>
```

Wiring an SSE broadcaster — wrap the routes that render pages
containing `StreamSSEBroadcastSource` in `StreamSSEBroadcastMiddleware` so the sid the
helper bakes into each token is available in `ctx`. The SSE endpoint
reads the cookie directly and does not need the middleware:

```go
sb := turbo.NewStreamBroker() // or redisbroker.NewStreamBroker(rdb) from turbo/redisbroker
mux.Handle(turbo.StreamSSEBroadcastPath, turbo.StreamSSEBroadcastHandler(sb))
mux.Handle("/", turbo.StreamSSEBroadcastMiddleware(pageHandler))

// later, from any handler / worker:
_ = turbo.Broadcast(ctx, sb, "messages", streamContent)
```

> **Production note:** the SSE endpoint verifies subscription tokens with an
> HMAC key read from `HOTWIRE_TURBO_STREAM_SECRET`. If unset, a random key is
> generated per process — fine for a single-process dev setup, but every
> replica in a horizontally scaled deployment must export the same value.

## Documentation

Full API documentation lives on [pkg.go.dev](https://pkg.go.dev/github.com/kakkky/hotwire-go).
Each helper's godoc includes the exact HTML it produces, both `html/template`
and templ call examples, and links back to the Turbo Handbook / Reference.

A dedicated documentation site with end-to-end examples is planned.

## Compatibility

`turbo.ScriptImport()` and `stimulus.ScriptLoad()` pin the runtimes they
load from the CDN. The pinned versions track what hotwire-go's helpers have
been validated against and are bumped alongside hotwire-go releases.

| hotwire-go | Turbo runtime | Stimulus runtime |
| ---------- | ------------- | ---------------- |
| current    | 8.0.23        | 3.2.2            |

Applications that ship Turbo or Stimulus through their own bundler or import
map do not need these helpers and are free to load any version compatible
with the helpers they use.

## Roadmap

- **WebSocket transport for Turbo Streams** — alongside the current SSE
  handler.

## License

[MIT](./LICENSE) © 2026 kakkky
