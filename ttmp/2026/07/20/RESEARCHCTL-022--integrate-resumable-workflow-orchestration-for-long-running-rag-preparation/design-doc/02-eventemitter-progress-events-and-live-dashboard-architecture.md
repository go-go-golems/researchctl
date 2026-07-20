---
Title: EventEmitter progress events and live dashboard architecture
Ticket: RESEARCHCTL-022
Status: active
Topics:
    - architecture
    - implementation-guide
    - researchctl
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-goja/modules/events/events.go
      Note: Existing Go-native events and node-events EventEmitter implementation
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-goja/pkg/jsevents/manager.go
      Note: Owner-safe connected-emitter adoption and Go-to-JavaScript delivery
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-goja/pkg/jsevents/watermill.go
      Note: Existing opt-in cross-process subscription adapter pattern
    - Path: abs:///home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/scheduler/scheduler.go
      Note: Ephemeral workflow transition observer source
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go
      Note: Current event-to-researchctl stdio process bridge
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go
      Note: Current typed aggregate RAG progress producer
    - Path: repo://internal/labsqlite/execution.go
      Note: Transactional committed event sequencing and replay authority
ExternalSources:
    - https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events
    - https://developer.mozilla.org/en-US/docs/Web/API/WebSocket
    - https://redis.io/docs/latest/develop/pubsub/
    - https://redis.io/docs/latest/develop/data-types/streams/
    - https://watermill.io/docs/pub-sub/
Summary: Architecture and implementation guide for typed progress events, Goja EventEmitter consumers, durable replay, and live dashboards across researchctl, rag-evaluation-system, and scraper.
LastUpdated: 2026-07-20T19:30:00Z
WhatFor: Design a non-blocking event plane that lets Go and JavaScript process progress internally while dashboards follow long-running work safely and reconnectably.
WhenToUse: Read before adding progress hubs, Goja event consumers, SSE/WebSocket endpoints, Redis fan-out, or dashboard state for researchctl and RAG workflows.
---


# EventEmitter progress events and live dashboard architecture

## Executive summary

Long researchctl and RAG runs already produce useful progress facts, but those facts are fragmented across three boundaries:

- scraper emits ephemeral scheduler callbacks;
- RAG operators call an optional `EmitEvent` function;
- `rag-worker` serializes those events as stdio frames, and researchctl commits them to `lab_events`.

The missing piece is not a new JavaScript EventEmitter implementation. Both researchctl and rag-evaluation-system already pin `go-go-goja v0.10.3`, and that release already contains:

- `require("events")` and `require("node:events")` with a Go-native Node-style `EventEmitter`;
- `pkg/jsevents.Manager`, which safely adopts a JavaScript-created emitter;
- `EmitterRef.Emit` and `EmitSync`, which marshal Go-originated events onto the owning Goja runtime thread;
- an opt-in Watermill subscription helper;
- `runtimeowner.RuntimeOwner`, which prevents background goroutines from touching Goja values directly.

The recommended design therefore **reuses those primitives** and adds an application-level progress architecture around them:

1. Define one versioned, typed progress payload shared by researchctl and RAG.
2. Add a small Go `progress.Hub` in each process for fan-out to independent sinks.
3. Treat researchctl's committed `lab_events` rows and scraper's persisted workflow state as the durable authorities.
4. Expose the Go hub to trusted JavaScript through a narrow `progress.connect(emitter, options)` host helper built on `jsevents.Manager`.
5. Serve dashboards from durable replay plus a live tail. Use **Server-Sent Events (SSE)** first because progress is predominantly server-to-browser, reconnectable, ordered text data.
6. Keep WebSocket support optional for a future authenticated control channel; do not require it for read-only progress.
7. Do not add Redis initially. When multiple dashboard instances or hosts require fan-out, publish committed events through an outbox/tailer to Redis Streams. Redis Pub/Sub alone is not a durable event ledger.

The most important design boundary is:

> EventEmitter is a process-local JavaScript delivery adapter, not the durable event store and not the cross-process transport.

Likewise, the in-memory hub is not evidence. An event becomes canonical researchctl evidence only after `ObservationSink.AppendEvent` commits it. A dashboard reconnects from that ledger using attempt sequence numbers, then follows new committed events. Scraper scheduler callbacks improve latency, but workflow snapshots must always be reconstructable from scraper's database.

The initial scraper integration design needs a focused revision. Its proposed observer bridge is directionally correct, but it must now distinguish four layers: domain event, process-local fan-out, durable commit, and external transport. The updated design should also add queue/backpressure rules, a Goja runtime boundary, and a durable replay API before promising dashboard behavior.

## 1. Direct recommendation

Build the event plane in this order:

1. **Contract first:** introduce `researchctl/pkg/labprogress` with typed envelopes, scope, counts, validation, and redaction tests.
2. **RAG producer adapters:** map current `rag.phase.progress/v1` and scraper scheduler events into the shared contract without source text or secrets.
3. **Researchctl commit notification:** wrap `ObservationSink` so successfully committed events are published to a process-local hub after the SQLite transaction commits.
4. **Replayable HTTP:** add snapshot, history, and SSE endpoints backed by `lab_events`; add equivalent workflow snapshot/tail endpoints backed by scraper's read service.
5. **Goja adapters:** install `jsevents.Install()` and a trusted `progress.connect` helper only in execution-capable runtime profiles.
6. **Dashboard:** build counters, phase timeline, failed-operation list, throughput, cache/provider-call panels, and connection-gap handling.
7. **Optional scale transport:** add Watermill plus Redis Streams only after there is a demonstrated multi-process requirement.

Do not begin with Redis, WebSocket, or a global JavaScript bus. Those choices would add infrastructure before defining the event contract and recovery semantics.

## 2. Terms and ownership

### 2.1 Producer event

A producer event is created where work happens: a scraper scheduler transition, a RAG batch completion, a cache hit, or a researchctl lifecycle transition. It has a producer sequence and occurrence time, but it may not yet be durable.

### 2.2 Committed event

A committed event is a producer event accepted into researchctl's `lab_events` table. Researchctl assigns an attempt-local ledger sequence and `recordedAt`. This is the canonical evidence stream for a laboratory attempt.

### 2.3 Snapshot

A snapshot is the current aggregate state reconstructed from a durable store. For scraper it is workflow/operation counts. For researchctl it is run/attempt status plus latest progress values. Snapshots let a client recover even when individual live notifications were dropped or compacted.

### 2.4 Process-local hub

A hub fans a typed Go event out to registered subscribers in one process. It is useful for stdio output, logs, Goja listeners, tests, and live HTTP connections. It is not durable.

### 2.5 JavaScript EventEmitter

The Goja EventEmitter is a JavaScript-facing synchronous listener registry. `jsevents.EmitterRef` safely schedules Go-originated delivery onto its owning runtime. It does not solve durable storage, cross-process distribution, or backpressure by itself.

### 2.6 External transport

SSE, WebSocket, and Redis are delivery mechanisms. They carry event records or snapshots; they do not define event truth.

## 3. Current state and evidence

### 3.1 go-go-goja already implements the required EventEmitter core

`go-go-goja/modules/events/events.go` implements `EventEmitter` in Go and registers both `events` and `node:events`. It supports `on`, `once`, `off`, `removeAllListeners`, `emit`, `listeners`, `rawListeners`, `listenerCount`, and `eventNames`. Delivery is synchronous and listener order is preserved.

Its package comment and implementation state that it is not goroutine-safe. Every method touching listeners or Goja values must run on the owning runtime goroutine. This is the same constraint that applies to every `*goja.Runtime`.

`go-go-goja/pkg/jsevents/manager.go` is the correct bridge. JavaScript creates an emitter, Go adopts it on the owner thread, and background goroutines retain only an `EmitterRef`. `EmitterRef.Emit` uses `RuntimeOwner.Post`; `EmitSync` uses `RuntimeOwner.Call`. Arguments become `goja.Value` instances inside the owner callback, not in the producing goroutine.

The existing test `TestManagerAdoptsJSCreatedEmitterAndEmitsFromGo` proves this path. The Watermill tests additionally prove message delivery, explicit acknowledgement, topic policy, and no-listener rejection behavior.

Both target repositories currently require `go-go-goja v0.10.3`. Inspection of that tag confirms it contains:

- `modules/events/events.go`;
- `pkg/jsevents/manager.go`;
- `pkg/jsevents/watermill.go`;
- the connected-emitter developer guide.

No dependency upgrade is required to prototype the design. The local go-go-goja checkout is at `v0.10.6`; focused tests passed with:

```text
GOWORK=off go test ./modules/events ./pkg/jsevents ./pkg/runtimeowner -count=1
```

### 3.2 RAG already has a producer callback

`rag-evaluation-system/pkg/ragoperators/types.go` defines:

```go
type Environment struct {
    // ...
    EmitEvent func(context.Context, Event) error
}
```

`pkg/ragoperators/represent.go` emits `rag.phase.progress/v1` with phase, completed, total, cache hits/misses, active work, failures, and provider calls. `combined_prepare.go` emits an initial and terminal progress value.

This is a good producer seam but not yet a full event system:

- it has one callback, not independently isolated subscribers;
- it does not assign a producer event ID or sequence;
- it does not define queue or overflow behavior;
- it does not distinguish ephemeral observation from committed evidence;
- it cannot be replayed in-process;
- errors returned by the callback can fail domain execution.

Progress observability should normally be best-effort and must not turn a valid provider result into a failed batch because a dashboard listener disconnected.

### 3.3 rag-worker already bridges events to researchctl

`cmd/rag-worker/main.go` implements an observer whose `Event` method writes a `researchctl-runner-stdio/v1` frame:

```go
frame{
    Type: "event",
    Event: map[string]any{
        "type":    v.Type,
        "payload": v.Payload,
    },
}
```

`researchctl/pkg/lab/processrunner/runner.go` decodes that frame and calls `ObservationSink.AppendEvent`. This preserves the existing process boundary and should remain the canonical route from RAG worker to researchctl.

The writer currently uses one `json.Encoder` from the execution goroutine. Once concurrent scraper operations emit progress, writes must be serialized explicitly or sent through one encoding sink goroutine. `json.Encoder` plus stdout is a protocol boundary, not a general concurrent event bus.

### 3.4 researchctl already has durable event sequencing and reconnectable CLI polling

`researchctl/internal/labsqlite/execution.go` validates event type, producer sequence, producer timestamp, and canonical JSON. It commits an attempt-local `sequence` into `lab_events` and returns the committed `EventRecord`.

`researchctl lab runs follow RUN_ID` already polls persisted run details, emits unseen records as NDJSON, and stops at a terminal run summary. Its comment states the correct principle: follow the immutable laboratory rather than worker stderr so a client can reconnect after interruption.

The shortcomings are implementation, not semantics:

- every poll reopens the store and loads complete run details;
- there is no query such as `ListEventsAfter(attemptID, sequence, limit)`;
- there is no post-commit notification hook;
- there is no SSE endpoint;
- there is no shared progress payload understood by a dashboard;
- no Goja helper subscribes to committed records.

### 3.5 scraper exposes useful but ephemeral scheduler events

`scraper/pkg/engine/scheduler/scheduler.go` defines an `Observer` with event kinds for workflow creation, operation lease/success/retry/failure, workflow update, queue throttling, and idle cycles. Events carry workflow/op/queue/runner IDs, attempt, status, safe message fields, and optional structured operation error.

The observer is currently supplied directly to `scheduler.New`, while rag-evaluation-system's `NewIntakeScheduler` passes `nil`. The first design correctly requires exposing the observer through the public workflow/runtime configuration.

These callbacks cannot be the only workflow event source. They disappear when no listener is attached and after process restart. Durable snapshots must come from scraper's store/read service. A future durable scraper transition table could improve history, but is not required for the first dashboard.

## 4. Requirements

### 4.1 Functional requirements

The event architecture must:

- expose preparation and query progress while work is running;
- allow multiple independent Go subscribers;
- allow trusted Goja scripts to observe events through EventEmitter;
- persist researchctl evidence before announcing that it is committed;
- provide reconnectable dashboard history and live tailing;
- correlate researchctl run, attempt, scraper workflow, operation, phase, and provider batch;
- preserve producer order where one producer defines it;
- represent cache hits, provider calls, active work, successes, failures, blocked work, and total work;
- publish terminal state even if intermediate UI updates were coalesced;
- support process restart without pretending in-memory listeners are durable;
- redact secrets, source text, prompts, generated text, and provider headers;
- preserve unknown cost as absent, not zero.

### 4.2 Reliability requirements

- Event sinks must not cause duplicate provider calls.
- A slow dashboard or JavaScript listener must not block a lease heartbeat.
- A disconnected live client must be able to replay from durable sequence.
- Duplicate live delivery is allowed; consumers deduplicate by stable coordinates.
- Terminal and error events must not be silently dropped.
- Event storage and progress counters must remain valid when no JavaScript runtime or HTTP server is enabled.

### 4.3 Non-goals

The first version will not:

- implement a new EventEmitter in either application;
- make Redis a mandatory runtime dependency;
- provide exactly-once cross-process delivery;
- allow JavaScript listeners to mutate canonical events or authorize retries;
- stream source documents, prompts, model responses, embeddings, or secrets;
- use progress events as the only source for final scientific metrics;
- replace scraper's workflow store or researchctl's laboratory ledger.

## 5. Proposed architecture

### 5.1 Four-layer model

```mermaid
flowchart TB
    subgraph Producers
      S[Scraper scheduler observer]
      R[RAG operators and providers]
      L[Researchctl lifecycle]
    end

    subgraph Process[Process-local event plane]
      N[Typed normalization adapters]
      H[Bounded progress.Hub]
      J[Goja EventEmitter adapter]
      O[stdio/log/metrics sinks]
    end

    subgraph Durable[Durable authorities]
      RE[(researchctl lab_events)]
      SW[(scraper workflow + ops)]
    end

    subgraph Delivery[Replay and live delivery]
      T[SQLite/scraper tailers]
      SSE[SSE gateway]
      WS[Optional WebSocket control gateway]
      RS[Optional Redis Streams bridge]
    end

    subgraph UI[Consumers]
      D[Progress dashboard]
      C[CLI follow]
      P[Internal JS processors]
    end

    S --> N
    R --> N
    L --> N
    N --> H
    H --> J --> P
    H --> O
    O --> RE
    S --> SW
    RE --> T
    SW --> T
    T --> SSE --> D
    T --> C
    T -. scale out .-> RS --> SSE
    WS -. authenticated commands .-> SW
```

This picture contains two paths that must not be confused:

- **observed path:** producer to in-process subscribers, useful for immediate internal processing;
- **committed path:** producer through the stdio/laboratory boundary into durable storage, authoritative for external dashboards and evidence.

### 5.2 Process topology

```mermaid
sequenceDiagram
    participant Scraper as scraper scheduler
    participant RAG as rag-worker
    participant JS as Goja processor
    participant Parent as researchctl process runner
    participant DB as lab.sqlite
    participant SSE as dashboard SSE

    Scraper->>RAG: scheduler event
    RAG->>RAG: normalize ProgressEvent
    RAG-->>JS: EmitterRef.Emit("progress", event)
    RAG->>Parent: stdio event frame
    Parent->>DB: AppendEvent transaction
    DB-->>Parent: committed sequence
    Parent-->>SSE: post-commit notification
    SSE-->>SSE: client reconnects with last sequence
    SSE->>DB: ListEventsAfter(sequence)
    DB-->>SSE: replay committed records
```

An internal JavaScript processor may see an event before researchctl commits it. Its output must therefore be treated as advisory unless it is separately persisted. Dashboards should consume the committed path.

## 6. Canonical progress contract

### 6.1 Keep researchctl's outer event record

Do not replace `lab.EventInput` or `lab.EventRecord`. They already encode the event type, producer order/time, ledger order/time, and payload. Define a shared payload schema for progress-aware events.

Recommended package:

```text
researchctl/pkg/labprogress/
  envelope.go
  counts.go
  validate.go
  redact.go
  typescript.go        # optional schema/DTS source
  *_test.go
```

RAG already imports researchctl's public `pkg/lab`, so importing a small `pkg/labprogress` contract does not introduce a new repository edge. Scraper remains domain-neutral; RAG maps scraper events into this contract.

### 6.2 Envelope

```go
package labprogress

type EnvelopeV1 struct {
    SchemaVersion string          `json:"schemaVersion"`
    EventID       string          `json:"eventId"`
    Producer      Producer        `json:"producer"`
    Scope         Scope           `json:"scope"`
    State         string          `json:"state,omitempty"`
    Message       string          `json:"message,omitempty"`
    Counts        *Counts         `json:"counts,omitempty"`
    Rate          *Rate           `json:"rate,omitempty"`
    DetailSchema  string          `json:"detailSchema,omitempty"`
    Detail        json.RawMessage `json:"detail,omitempty"`
    DerivedFrom   string          `json:"derivedFromEventId,omitempty"`
}

type Producer struct {
    Name     string `json:"name"`      // rag-worker, scraper, researchctl
    Instance string `json:"instance"`  // safe worker/process identity
    Version  string `json:"version"`
}

type Scope struct {
    RunID                  string `json:"runId,omitempty"`
    AttemptID              string `json:"attemptId,omitempty"`
    WorkflowID             string `json:"workflowId,omitempty"`
    WorkflowIdentityDigest string `json:"workflowIdentityDigest,omitempty"`
    OperationID            string `json:"operationId,omitempty"`
    BatchID                 string `json:"batchId,omitempty"`
    Phase                   string `json:"phase,omitempty"`
}

type Counts struct {
    Total         *int64 `json:"total,omitempty"`
    Pending       *int64 `json:"pending,omitempty"`
    Ready         *int64 `json:"ready,omitempty"`
    Active        *int64 `json:"active,omitempty"`
    Succeeded     *int64 `json:"succeeded,omitempty"`
    Failed        *int64 `json:"failed,omitempty"`
    Blocked       *int64 `json:"blocked,omitempty"`
    Canceled      *int64 `json:"canceled,omitempty"`
    CacheHits     *int64 `json:"cacheHits,omitempty"`
    CacheMisses   *int64 `json:"cacheMisses,omitempty"`
    ProviderCalls *int64 `json:"providerCalls,omitempty"`
}
```

Pointers distinguish unknown from known zero. That matters for provider cost and also for counters that a producer cannot compute reliably.

Example producer frame:

```json
{
  "type": "rag.preparation.workflow.progress/v1",
  "producerSequence": 724,
  "producerOccurredAt": "2026-07-20T18:32:15.123456Z",
  "payload": {
    "schemaVersion": "researchctl-progress-envelope/v1",
    "eventId": "evt_01KXZ...",
    "producer": {
      "name": "rag-worker",
      "instance": "worker-02",
      "version": "rag-worker/v2"
    },
    "scope": {
      "workflowId": "rag-prep-sha256-...",
      "workflowIdentityDigest": "sha256:...",
      "operationId": "combined-00417",
      "batchId": "batch-sha256-...",
      "phase": "combined-preparation"
    },
    "state": "running",
    "counts": {
      "total": 904,
      "ready": 180,
      "active": 3,
      "succeeded": 719,
      "failed": 2,
      "blocked": 1,
      "cacheHits": 2,
      "providerCalls": 717
    }
  }
}
```

### 6.3 Event taxonomy

Keep event type names stable and versioned:

| Event type | Purpose |
|---|---|
| `rag.preparation.workflow.attached/v1` | Link an outer attempt to one durable workflow identity. |
| `rag.preparation.workflow.progress/v1` | Aggregate snapshot suitable for progress bars and reconnect recovery. |
| `rag.preparation.operation.transition/v1` | One operation lease/success/failure/retry/block transition. |
| `rag.preparation.provider.call/v1` | Safe call boundary and usage counters, without prompt/response text. |
| `rag.preparation.cache/v1` | Cache hit/miss/corruption or validated write. |
| `rag.preparation.workflow.completed/v1` | Terminal prepared-bundle publication. |
| `researchctl.attempt.transition/v1` | Attempt lifecycle transition. |
| `researchctl.progress.gap/v1` | Live subscriber overflow; replay is required. |
| `researchctl.progress.snapshot/v1` | Current aggregate after attach/reconnect or periodic coalescing. |

Do not encode every state as free-form `message`. Machines use type, state, scope, counts, and a detail schema. `message` is short, redacted operator text.

### 6.4 IDs and sequence semantics

There are three distinct coordinates:

1. `eventId`: globally unique producer identity, used for deduplication.
2. `producerSequence`: monotonic within one producer stream; already represented by `lab.EventInput`.
3. `EventRecord.sequence`: monotonic within one researchctl attempt and assigned transactionally.

Dashboard cursors use `(attemptId, EventRecord.sequence)`, not timestamps. Cross-attempt views order by recorded time and display attempt boundaries; they must not pretend there is a single total order across processes.

Delivery is at-least-once at reconnect boundaries. A client can receive the last event again. Reducers must be idempotent.

### 6.5 Snapshot versus transition events

Transition events explain what happened. Snapshots answer what is true now. Keep both:

- operation transitions are useful for diagnosis and audit;
- coalesced snapshots are efficient for dashboards;
- terminal state is always emitted as both a terminal transition and final snapshot;
- a reconnect first loads a snapshot, then replays transitions after its cursor.

## 7. Go process-local hub

### 7.1 API sketch

The hub should contain no Goja dependency:

```go
package progress

type Event struct {
    Type               string
    ProducerSequence   int64
    ProducerOccurredAt time.Time
    Payload            labprogress.EnvelopeV1
}

type Sink interface {
    HandleProgress(context.Context, Event) error
}

type SinkFunc func(context.Context, Event) error

type Subscription interface {
    Events() <-chan Event
    Close() error
}

type Hub interface {
    Publish(context.Context, Event) PublishResult
    Subscribe(SubscriptionOptions) (Subscription, error)
    Close(context.Context) error
}

type SubscriptionOptions struct {
    Name       string
    Buffer     int
    Filter     Filter
    Overflow   OverflowPolicy
    CoalesceBy func(Event) string
}
```

Use a bounded mailbox per subscriber. One slow listener must not stop other listeners.

### 7.2 Overflow policy

Recommended policies:

- `Block`: test-only or explicitly critical sink; never use on provider/lease paths.
- `DropNewest`: useful for verbose debug events.
- `DropOldest`: useful for live UI updates.
- `CoalesceSnapshot`: replace the prior pending snapshot for the same workflow/phase.
- `FailSubscriber`: disconnect a broken consumer and emit a health signal.

Terminal, error, and gap events are priority events. If a buffer cannot accept them, disconnect that subscriber and require replay rather than silently dropping the terminal fact.

`Publish` should report delivered, coalesced, dropped, and disconnected counts to operational metrics. It should not return subscriber listener errors to RAG domain code.

### 7.3 Event sinks should not fail domain work

Replace direct callback composition like:

```go
if err := env.EmitEvent(ctx, event); err != nil {
    return err
}
```

with an explicit policy:

```go
result := env.Progress.Publish(ctx, event)
if result.InternalFailure != nil {
    env.Diagnostics.Report(result.InternalFailure)
}
```

A mandatory evidence sink is different: failure to write the stdio protocol or researchctl ledger may fail the outer attempt because evidence would be incomplete. Keep that policy at the process/runner boundary, not inside `ExecuteCombinedBatch` after a provider result has already been validated.

### 7.4 Adapters

Implement narrow adapters:

```text
scraper scheduler.Observer
    -> ScraperProgressAdapter
    -> progress.Hub

ragoperators Event
    -> RAGProgressAdapter
    -> progress.Hub

progress.Hub
    -> StdioEventSink
    -> researchctl process runner

progress.Hub
    -> GojaEventSink
    -> EmitterRef
```

The scraper adapter periodically reads aggregate operation counts from the store after meaningful transitions. Do not derive complete counts solely by incrementing callbacks; process restart or an event gap would make them wrong.

## 8. Goja EventEmitter integration

### 8.1 JavaScript API

Use the established connected-emitter shape:

```javascript
const EventEmitter = require("events");
const progressEvents = new EventEmitter();

const connection = progress.connect(progressEvents, {
  runId: "run_01...",
  workflowId: "rag-prep-sha256-...",
  replay: "snapshot",
  eventTypes: [
    "rag.preparation.workflow.progress/v1",
    "rag.preparation.operation.transition/v1"
  ]
});

progressEvents.on("progress", (event) => {
  console.log(event.scope.phase, event.counts?.succeeded, event.counts?.total);
});

progressEvents.on("gap", (gap) => {
  console.warn("replay required after", gap.afterSequence);
});

progressEvents.on("error", (error) => {
  console.error(error.code, error.message);
});

connection.close();
```

Do not create an application-wide `globalThis.progressEvents` emitter by default. The script creates and owns listeners; the host adopts a specific emitter and applies explicit scope/filter policy.

### 8.2 Host helper

Recommended application package:

```text
researchctl/pkg/jsprogress/
rag-evaluation-system/pkg/jsprogress/
```

If the implementations converge, move only the generic adapter into go-go-goja later. The typed event contract remains application-owned.

Initializer sketch:

```go
type HelperOptions struct {
    Source     ProgressSource
    AllowScope func(ScopeFilter) bool
    MaxBuffer  int
    OnError    func(error)
}

func Helper(opts HelperOptions) engine.RuntimeInitializer
```

The runtime factory must install the manager before the helper:

```go
factory, err := engine.NewRuntimeFactoryBuilder().
    WithRuntimeInitializers(
        jsevents.Install(jsevents.WithErrorHandler(reportJSListenerError)),
        jsprogress.Helper(jsprogress.HelperOptions{
            Source: hub,
            AllowScope: allowCurrentAttemptOnly,
            MaxBuffer: 256,
        }),
    ).
    Build()
```

Inside `progress.connect`:

1. Decode and validate lowerCamel options.
2. Enforce host scope policy.
3. Call `manager.AdoptEmitterOnOwner(call.Argument(0))` while already on the owner thread.
4. Create a bounded Go subscription.
5. Start one forwarding goroutine that receives plain Go events only.
6. Call `EmitterRef.Emit(ctx, "progress", typedPayload)`.
7. Attach subscription cancellation to `EmitterRef.SetCancel`.
8. Return `{id, close()}`.

### 8.3 Thread-safety invariant

Never send any of these to the forwarding goroutine:

- `*goja.Runtime`;
- `goja.Value`;
- `*goja.Object`;
- JavaScript functions.

The goroutine carries immutable Go structs. `EmitterRef` converts them to JavaScript values inside `RuntimeOwner.Post`.

### 8.4 Typed JavaScript objects

The connected-emitter guide recommends typed Go payloads with explicit lowerCamel builders rather than `map[string]any`. Follow that guidance:

```go
func (e EventView) ToValue(vm *goja.Runtime) goja.Value {
    obj := vm.NewObject()
    mustSet(obj, "schemaVersion", e.SchemaVersion)
    mustSet(obj, "eventId", e.EventID)
    mustSet(obj, "eventType", e.EventType)
    mustSet(obj, "sequence", e.Sequence)
    mustSet(obj, "scope", scopeValue(vm, e.Scope))
    mustSet(obj, "counts", countsValue(vm, e.Counts))
    return obj
}
```

Freeze or deep-copy payload objects before listener delivery so one listener cannot change what a later listener sees. Never expose a mutable Go map shared with the producer.

### 8.5 Listener failures and time budgets

EventEmitter invokes listeners synchronously. One listener exception stops later listeners for that emission and is reported by `jsevents.WithErrorHandler` for asynchronous `Emit`.

Application policy:

- listener exceptions mark the processor unhealthy but do not fail the RAG operation;
- repeated exceptions close that connection;
- a stuck JavaScript listener must not block the producer because the producer writes only to a bounded mailbox;
- runtime supervisors should recycle a processor runtime that exceeds a time budget;
- listener execution must not run on scraper lease-heartbeat goroutines;
- use one runtime per untrusted processor if failure isolation matters.

`RuntimeOwner.MaxWait` controls scheduling/wait behavior; it is not a general JavaScript CPU quota. A hard listener timeout requires runtime interruption/supervision and should be tested separately.

### 8.6 Internal processing versus control

The progress emitter is observational by default. JavaScript may:

- update an in-memory summary;
- log safe diagnostics;
- derive a metric;
- emit a separately namespaced derived observation;
- trigger a notification through an explicitly authorized host capability.

It may not directly:

- mark an operation succeeded;
- rewrite canonical events;
- retry failed provider calls;
- cancel workflows;
- alter cache identity;
- mutate a researchctl attempt.

If adaptive control is later required, define a separate command API with authorization, idempotency keys, validation, and audit events. Do not overload EventEmitter return values.

### 8.7 xgoja packaging

`events` and `node:events` are already included by the go-go-goja core xgoja provider. The application-specific `progress` helper requires runtime state, so it must not be a plain global registration available in safe authoring runtimes.

For generated binaries:

- package the helper in the RAG/researchctl xgoja provider;
- require an execution-capable runtime profile with a host `ProgressSource`;
- expose TypeScript declarations for `connect` and payloads;
- omit the helper from plan-only/project-loading runtimes;
- test provider registration and a generated-runtime `require("events")` plus `progress.connect` smoke path.

## 9. Durable replay and dashboard APIs

### 9.1 Researchctl query API

Add focused store methods instead of repeatedly loading full exports:

```go
type EventCursor struct {
    AttemptID string
    Sequence  int64
}

func (s *Store) ListAttemptEventsAfter(
    ctx context.Context,
    attemptID string,
    afterSequence int64,
    limit int,
) ([]lab.EventRecord, error)

func (s *Store) GetRunProgressSnapshot(
    ctx context.Context,
    runID string,
) (labprogress.RunSnapshot, error)
```

Indexes already include `(attempt_id, sequence)`, which fits the tail query.

### 9.2 HTTP API

Initial read-only API:

```text
GET /api/v1/lab/runs/{runId}/progress
GET /api/v1/lab/runs/{runId}/events?attemptId=...&after=...&limit=...
GET /api/v1/lab/runs/{runId}/events/stream?attemptId=...&after=...

GET /api/v1/workflows/{workflowId}/progress
GET /api/v1/workflows/{workflowId}/ops
GET /api/v1/workflows/{workflowId}/events/stream?after=...
```

The RAG server already uses Go 1.22 `http.ServeMux` patterns under `/api/v1/workflows`, so SSE can extend that standard-library surface without adding an HTTP framework.

### 9.3 SSE framing

SSE is the recommended first live transport:

```text
id: attempt_01...:724
event: rag.preparation.workflow.progress.v1
data: {"schemaVersion":"researchctl-live-event/v1",...}

```

Behavior:

1. Validate run/attempt authorization.
2. Read `after` from query or `Last-Event-ID`.
3. Replay committed records in bounded pages.
4. Subscribe to local post-commit notifications.
5. Periodically query durable events after the last cursor, even if notifications are missed.
6. Send heartbeat comments to keep proxies from closing idle streams.
7. Stop on request context cancellation.
8. Close after terminal state only after all committed records are flushed.

MDN documents SSE as a one-way connection and `EventSource` as automatically reconnecting; SSE event IDs update the client's last event ID. These semantics match read-only progress well.

### 9.4 WebSocket

WebSocket is not the default because progress delivery is primarily one-way. It becomes useful when one connection must multiplex many run subscriptions or carry authenticated operator commands.

If added:

- keep progress messages replayable from the same durable cursor API;
- authenticate during upgrade and authorize every subscription/command;
- use bounded per-client queues;
- disconnect slow consumers and require replay;
- keep retry/cancel commands separate from event acknowledgement;
- record accepted commands as audit events.

MDN notes that the classic browser WebSocket API has no backpressure. The server must therefore bound queues and disconnect or coalesce rather than buffer without limit.

### 9.5 Redis and Watermill

Do not add Redis for a single researchctl process plus one local dashboard. SQLite replay and an in-process notifier are simpler and preserve the existing evidence model.

When deployment requires multiple dashboard replicas or cross-host fan-out:

```mermaid
flowchart LR
    DB[(lab_events)] --> Tailer[Committed-event tailer/outbox]
    Tailer --> Stream[(Redis Stream)]
    Stream --> GatewayA[SSE gateway A]
    Stream --> GatewayB[SSE gateway B]
    Stream --> JS[Watermill / Goja processor]
```

Use Redis Streams, not plain Pub/Sub, when replay or offline consumers matter. Redis documentation states that Pub/Sub is at-most-once: a disconnected subscriber loses messages. Streams persist messages and support stronger processing patterns.

Watermill is a useful Go abstraction at this boundary:

- a publisher adapter writes committed events to the selected backend;
- subscriber adapters feed dashboard gateways or `jsevents.WatermillHelper`;
- message UUID can carry `eventId`;
- metadata carries schema/type/scope identifiers;
- payload carries canonical JSON;
- consumers acknowledge only after processing or cursor persistence.

Do not connect `jsevents.WatermillHelper` directly to raw provider progress without the typed contract and topic allowlist. Do not expose arbitrary topic subscription to JavaScript.

### 9.6 Publish-after-commit

Never do this:

```text
publish Redis/SSE -> commit lab_events
```

A crash between those operations shows a dashboard event that does not exist in evidence.

Prefer:

```text
commit lab_events -> notify local hub
```

For Redis, tail committed rows or use an outbox transaction. A tailer may publish a row more than once after restart, so event IDs and ledger cursor make consumption idempotent.

Post-commit notification failure must not make `AppendEvent` return an error after the database commit; that would invite a producer retry and duplicate evidence. Report notifier health separately and let clients poll/replay.

## 10. Dashboard read model

### 10.1 Core panels

A useful first dashboard should show:

- run and attempt status;
- attached scraper workflow identity;
- current phase;
- total/pending/ready/active/succeeded/failed/blocked/canceled operations;
- percentage complete based on terminal operations over total;
- cache hits/misses and provider calls;
- throughput and estimated completion range, clearly marked as an estimate;
- failed operation IDs and safe error codes;
- latest transitions and warnings;
- connection state, last committed sequence, and whether replay is occurring;
- final prepared bundle artifact when published.

### 10.2 Reducer

The browser uses an idempotent reducer:

```typescript
function apply(state: RunProgress, event: LiveEvent): RunProgress {
  const key = `${event.attemptId}:${event.sequence}`;
  if (state.seen.has(key)) return state;

  if (event.payload.schemaVersion === "researchctl-progress-envelope/v1") {
    state = reduceProgressEnvelope(state, event.payload);
  } else {
    state = appendOpaqueTimelineEvent(state, event);
  }

  state.seen.add(key);
  state.cursor = { attemptId: event.attemptId, sequence: event.sequence };
  return state;
}
```

A snapshot replaces aggregate counters but not immutable timeline history. A transition updates the timeline and may update a known operation state. Unknown event schemas remain visible as opaque records rather than crashing the stream.

### 10.3 ETA

ETA is operational guidance, not evidence. Calculate it from a rolling window of completed homogeneous batches, and omit it when:

- fewer than a minimum sample completed;
- batch sizes differ materially;
- retries dominate;
- provider throttling is active;
- the phase has unknown total work.

Never store an estimate as provider cost or a scientific metric.

## 11. Backpressure, volume, and coalescing

Progress events can become more expensive than work if every token, cache lookup, or heartbeat is sent to every dashboard. Define budgets:

- operation transitions: always preserve;
- aggregate snapshot: at most 2-5 per second per workflow during bursts;
- provider usage: one event per completed call, with no prompt/response;
- lease heartbeat: metric/counter, not one durable event per heartbeat unless diagnosing;
- idle scheduler cycles: do not persist continuously;
- debug traces: separate opt-in stream with retention limits.

Coalescing occurs only for live snapshots. The durable ledger may use periodic snapshots plus exact state transitions. If a live mailbox overflows, emit `researchctl.progress.gap/v1` and have the client replay from its durable cursor.

## 12. Failure and lifecycle semantics

### 12.1 Outer attempt ends while workflow continues

The event stream records:

1. final attached-workflow snapshot;
2. outer attempt cancellation/timeout;
3. the workflow ID and durable status;
4. whether leasing stopped or a separate worker remains active.

A later attempt attaches to the same workflow and emits a new attachment event with prior counts. Dashboard history shows both attempts linked to one workflow.

### 12.2 JavaScript runtime closes

`connection.close()` cancels only that subscription. Runtime shutdown cancels all helper contexts and closes emitter refs. It does not cancel the researchctl attempt or scraper workflow.

### 12.3 Dashboard disconnects

No producer behavior changes. The browser reconnects using the last committed cursor. If its cursor has been compacted in a future retention policy, the server returns a current snapshot and a new cursor with an explicit gap indicator.

### 12.4 Redis unavailable

With Redis as optional fan-out, committed work continues. Tailer lag and broker health are visible operational metrics. Dashboards may fall back to direct database polling if deployed together.

## 13. Security and data minimization

Progress surfaces expand the audience for run metadata. Apply these rules before events reach any hub:

- allow only safe IDs, counts, phase/status values, durations, model IDs already authorized for evidence, and stable error codes;
- exclude API keys, bearer tokens, environment dumps, request headers, profile secrets, prompt text, generated text, source chunks, query text, and embeddings;
- cap message/detail sizes before stdio, SQLite, Redis, Goja, and HTTP;
- use strict JSON decoding and reject unknown fields for versioned detail schemas;
- authorize run/workflow access on snapshot, history, SSE, and WebSocket endpoints;
- disable arbitrary JavaScript topic/run selection through `AllowScope`;
- keep operator commands authenticated and audited separately;
- apply secret/source canaries in unit and integration tests;
- never place provider credentials in EventEmitter objects or Redis metadata.

## 14. Decision records

### Decision 1: Reuse go-go-goja EventEmitter and connected emitters

- **Context:** Both applications need JavaScript observers, and go-go-goja already supplies a Go-native EventEmitter and owner-safe Go bridge.
- **Options considered:** implement another emitter; use raw callbacks; use existing `events` plus `jsevents`.
- **Decision:** Reuse `events`, `jsevents.Manager`, and `EmitterRef`.
- **Rationale:** It preserves Goja ownership and is already present in pinned v0.10.3.
- **Consequences:** Applications only build typed source/filter helpers; no duplicate emitter semantics.
- **Status:** accepted.

### Decision 2: Keep EventEmitter process-local

- **Context:** JavaScript listeners are in-memory and runtime-owned.
- **Options considered:** treat EventEmitter as the canonical bus; persist listener state; use it as an adapter.
- **Decision:** EventEmitter is a delivery adapter only.
- **Rationale:** It cannot survive process death or provide cross-process replay.
- **Consequences:** Durable stores and transports remain explicit.
- **Status:** accepted.

### Decision 3: Persist before external live notification

- **Context:** Dashboard output must agree with researchctl evidence.
- **Options considered:** publish first; dual-write; commit then notify/tail.
- **Decision:** Commit `lab_events` first, then notify. Redis tails committed rows/outbox.
- **Rationale:** Prevents phantom events and allows reconnect.
- **Consequences:** Live delivery may lag slightly; notifier failure is recoverable by polling.
- **Status:** accepted.

### Decision 4: SSE is the first browser transport

- **Context:** Progress is server-to-client and reconnect/replay matters.
- **Options considered:** polling; SSE; WebSocket; WebTransport.
- **Decision:** Snapshot/history REST plus SSE live tail.
- **Rationale:** One-way semantics, browser reconnection, event IDs, and standard HTTP fit current needs.
- **Consequences:** Operator commands use normal authenticated HTTP initially.
- **Status:** proposed.

### Decision 5: WebSocket is optional and control is separate

- **Context:** Future dashboards may need multiplexing or interactive operations.
- **Options considered:** combine progress and commands immediately; defer; separate channels.
- **Decision:** Defer WebSocket until needed; keep command authorization/audit separate from progress acknowledgements.
- **Rationale:** Reduces complexity and prevents UI delivery semantics from controlling work.
- **Consequences:** Initial dashboard uses SSE plus POST actions.
- **Status:** proposed.

### Decision 6: Redis is a scale-out option, not a prerequisite

- **Context:** A single host already has SQLite durability and local HTTP.
- **Options considered:** Redis Pub/Sub from day one; Redis Streams; no broker.
- **Decision:** Start brokerless. Add committed-event tailing to Redis Streams for demonstrated multi-process deployments.
- **Rationale:** Avoids a new failure domain; Pub/Sub alone loses offline messages.
- **Consequences:** Cross-host fan-out is a later phase.
- **Status:** proposed.

### Decision 7: Internal JavaScript processors are observers by default

- **Context:** Scripts are useful for derived metrics/notifications but can fail or hang.
- **Options considered:** allow listeners to affect operation outcome; synchronous hooks; isolated observers.
- **Decision:** Isolated, bounded observer runtimes; no implicit control authority.
- **Rationale:** Observability must not duplicate provider work or corrupt evidence.
- **Consequences:** Adaptive control requires a separate command design.
- **Status:** proposed.

### Decision 8: Shared progress payload belongs with researchctl's lab contract

- **Context:** RAG already emits into researchctl and both need the same dashboard schema.
- **Options considered:** duplicate structs; put domain schema in go-go-goja; create a new repository; add `researchctl/pkg/labprogress`.
- **Decision:** Add a small domain-neutral public package under researchctl; RAG maps its events into it.
- **Rationale:** Researchctl owns the committed evidence boundary, while go-go-goja should remain domain-neutral.
- **Consequences:** Version the package carefully; scraper is adapted without importing it.
- **Status:** proposed.

## 15. Implementation plan

### Phase E0: Contract and regression fixtures

Repositories: researchctl and rag-evaluation-system.

Tasks:

1. Define representative attachment, snapshot, transition, cache, provider-call, gap, and terminal fixtures.
2. Add strict validation and redaction tests.
3. Define stable event type and detail schema constants.
4. Document producer/ledger sequence semantics.
5. Add a secret/source-text canary corpus to event tests.

Exit criteria:

- fixtures round-trip canonically;
- unknown/negative counters and unsafe event types are rejected;
- absent counters remain absent rather than zero;
- no fixture contains source text or secrets.

### Phase E1: Go hub and RAG adapters

Repository: rag-evaluation-system.

Suggested files:

```text
pkg/progress/
  event.go
  hub.go
  subscription.go
  coalesce.go
  hub_test.go

internal/preparationworkflow/
  progress_adapter.go
  scraper_observer.go
  snapshot.go
```

Tasks:

1. Implement bounded per-subscriber mailboxes.
2. Add coalesced snapshot and priority terminal delivery.
3. Adapt `ragoperators.Environment.EmitEvent` to the hub while preserving the existing facade.
4. Adapt scraper observer events and persisted workflow counts.
5. Serialize stdio frames through one sink goroutine.
6. Add race, overflow, cancellation, and slow-subscriber tests.

Exit criteria:

- a blocked subscriber cannot delay provider execution or lease heartbeat;
- transition order is preserved per producer;
- terminal state either arrives or causes an explicit gap/disconnect;
- `go test -race` passes.

### Phase E2: Researchctl committed-event source

Repository: researchctl.

Suggested files:

```text
pkg/labprogress/
internal/labsqlite/event_query.go
internal/labsqlite/event_query_test.go
pkg/lab/observing_sink.go
pkg/lab/progress_source.go
```

Tasks:

1. Add `ListAttemptEventsAfter` and snapshot queries.
2. Add a sink decorator or laboratory hook that publishes only after successful commit.
3. Ensure notifier errors cannot turn a committed append into a retryable producer error.
4. Refactor `lab runs follow` to use incremental queries.
5. Test reconnect, duplicate suppression, concurrent appends, terminal flushing, and cross-process polling.

Exit criteria:

- follow does not reload full exports;
- replay from sequence N returns exactly records greater than N;
- concurrent commits retain contiguous attempt-local sequences;
- a missed notification is recovered by polling.

### Phase E3: Goja connected progress helper

Repositories: researchctl and rag-evaluation-system.

Tasks:

1. Implement an application helper around `jsevents.Manager.AdoptEmitterOnOwner`.
2. Install `jsevents.Install()` before the helper.
3. Add typed lowerCamel payload builders and TypeScript declarations.
4. Enforce `AllowScope`, event-type filters, and buffer caps.
5. Close subscriptions on connection close and runtime shutdown.
6. Add tests for Go-to-JS delivery, ordering, error handling, slow listeners, close, and denied scopes.
7. Add xgoja provider/runtime-profile tests if generated binaries expose the helper.

Exit criteria:

- no background goroutine touches Goja values;
- listener exceptions are reported but do not fail RAG work;
- connection close stops future delivery;
- safe authoring runtimes do not expose the helper.

### Phase E4: SSE dashboard backend

Repositories: researchctl first, then rag-evaluation-system.

Tasks:

1. Add snapshot/history/SSE handlers with standard `net/http`.
2. Support `Last-Event-ID` and query cursors.
3. Add heartbeat, bounded page replay, authorization hooks, and slow-client limits.
4. Add scraper workflow snapshot streaming through existing workflow API seams.
5. Test proxy-style disconnect, reconnect, duplicate last event, terminal close, and unauthorized access.

Exit criteria:

- a browser can disconnect and resume without losing committed events;
- a slow client is disconnected without affecting execution;
- terminal state and final cursor are visible;
- payload canaries remain absent.

### Phase E5: Dashboard UI

Repository: rag-evaluation-system web application or a focused researchctl workbench frontend.

Tasks:

1. Implement typed event decoder and idempotent reducer.
2. Add run/attempt/workflow correlation header.
3. Add aggregate counters, progress meter, phase timeline, cache/provider stats, failures, and latest transitions.
4. Display connection/replay/gap state.
5. Add Storybook fixtures for cold, warm, interrupted, resumed, blocked, failed, and completed runs.
6. Avoid quality claims; label ETA as operational estimate.

Exit criteria:

- all fixture states render;
- duplicate events do not double counters;
- unknown schema versions degrade safely;
- reconnect visibly catches up.

### Phase E6: Optional Redis/Watermill scale-out

Only begin after a multi-process need is demonstrated.

Tasks:

1. Implement a committed-row tailer or transactional outbox.
2. Publish canonical messages through Watermill to Redis Streams.
3. Add idempotent consumer cursors and lag metrics.
4. Bridge selected topics to Goja through allowlisted subscriptions.
5. Test broker outage, duplicate delivery, restart replay, retention, and poison messages.

Exit criteria:

- laboratory execution succeeds while Redis is unavailable;
- no dashboard event can exist without a committed source row;
- duplicate stream messages do not duplicate UI state;
- topic authorization is enforced.

## 16. Test strategy

### 16.1 Contract tests

- strict envelope decode;
- canonical JSON round-trip;
- negative/impossible counts rejected;
- known terminal states require coherent counts;
- unknown cost/counters remain omitted;
- source/prompt/secret canaries rejected;
- maximum payload and message sizes enforced.

### 16.2 Hub tests

- subscriber isolation;
- ordering under concurrent publishers;
- coalescing by workflow/phase;
- overflow emits gap;
- terminal priority;
- close during publish;
- race suite with repeated subscribe/unsubscribe.

### 16.3 Goja tests

- `require("events")` available under pinned version;
- JavaScript-created emitter adopted on owner thread;
- Go goroutine emits typed event through `EmitterRef`;
- listener order and once behavior;
- listener exception reports through error handler;
- denied scope throws before subscription;
- close cancels source;
- runtime shutdown leaves no forwarding goroutine.

### 16.4 Persistence/replay tests

- append then notify ordering;
- notifier failure after commit;
- list-after cursor pagination;
- duplicate reconnect event;
- concurrent attempts;
- process restart with empty in-memory hub;
- workflow snapshot reconstruction after missed scheduler callbacks.

### 16.5 Transport tests

- SSE content type and framing;
- event ID cursor;
- `Last-Event-ID` replay;
- heartbeat;
- slow client disconnect;
- cancellation cleanup;
- authorization;
- Redis duplicate/outage/restart only in optional phase.

### 16.6 End-to-end scenario

A fixture-backed 20-batch workflow should:

1. attach to researchctl;
2. stream progress to an internal Goja listener and browser SSE client;
3. fail batch 7 while siblings continue;
4. disconnect the browser;
5. terminate the outer attempt;
6. restart researchctl and reconnect the browser from a durable cursor;
7. manually retry batch 7;
8. finalize the prepared bundle;
9. show one linked workflow across two immutable attempts;
10. contain no source text or secrets in SQLite, SSE capture, or JavaScript values.

## 17. Required revisions to the scraper integration design

The original design remains valid on workflow identity, batch isolation, validation-before-cache, and nested researchctl/scraper/RAG ownership. Revise these areas:

1. Replace the single observer-to-researchctl sketch with the four-layer event model.
2. State that scraper scheduler events are ephemeral and snapshots come from persisted workflow state.
3. Add the typed progress envelope and sequence semantics.
4. Add a bounded process-local hub and explicit overflow policy.
5. Add the Goja `progress.connect` adapter built on existing go-go-goja `jsevents`.
6. Make researchctl post-commit replay the dashboard authority.
7. Add SSE as the initial live transport and defer Redis/WebSocket.
8. Add event-plane tasks to scraper hardening, RAG workflow implementation, and researchctl integration phases.
9. Add backpressure, listener-failure, replay, and data-leak tests.
10. Add `progress.go`, `goja_adapter.go`, and SSE handlers to file-level guidance.

## 18. Risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| JavaScript listener blocks runtime | processor stops consuming | bounded mailbox, runtime supervision, connection health, no producer blocking |
| Event flood overloads SQLite/UI | execution and dashboard degrade | transition budgets, snapshot coalescing, payload caps, pagination |
| Live event sent before commit | phantom evidence | commit first; tail committed rows/outbox |
| Scheduler callbacks missed | wrong dashboard counts | rebuild snapshots from scraper store |
| Redis Pub/Sub loses disconnected events | incomplete UI | no Redis initially; Streams plus durable source when scaling |
| WebSocket client cannot keep up | unbounded memory | bounded queues, coalescing, disconnect and replay |
| Duplicate reconnect delivery | double counts | attempt sequence cursor and idempotent reducer |
| Event payload leaks text/secrets | security/provenance failure | typed allowlists, canary tests, size caps |
| Observer error fails provider work | unnecessary retries/cost | isolate best-effort sinks from mandatory evidence boundary |
| Multiple ledgers confuse operators | opaque state | explicit run/attempt/workflow correlation in every snapshot |

## 19. Open questions

1. Should `labprogress` live under `pkg/labprogress` or `pkg/lab/progress`? Prefer the former to avoid making `pkg/lab` depend on transport code.
2. Should researchctl host the first dashboard, or should rag-eval's existing web server aggregate both laboratory and workflow views? The event contract supports either; rag-eval already has workflow API routes.
3. How long should transition events remain in the laboratory? Current immutable evidence suggests retaining all run events; a high-volume debug stream should be a separate artifact.
4. Should a detached scraper workflow continue emitting into a researchctl attempt? No by default: once the attempt is terminal it rejects writes. A separate workflow dashboard can continue from scraper state, and the next attempt records a new attachment.
5. Do internal JavaScript processors need derived-event persistence in the first release? Prefer no; start with logging/metrics and design derived evidence separately.
6. Is SSE authentication cookie-based, bearer-token-based, or local-only for the first deployment? Decide before exposing beyond loopback.
7. Does scraper need a durable operation-transition table later? Current state plus researchctl events may be sufficient, but a standalone workflow audit may justify it.

## 20. Intern review guide

Read in this order:

1. `go-go-goja/modules/events/events.go` for synchronous emitter semantics.
2. `go-go-goja/pkg/jsevents/manager.go` for owner-safe background delivery.
3. `go-go-goja/pkg/jsevents/watermill.go` for an opt-in connected helper.
4. `rag-evaluation-system/pkg/ragoperators/types.go` and `represent.go` for current producers.
5. `rag-evaluation-system/cmd/rag-worker/main.go` for the stdio bridge.
6. `researchctl/pkg/lab/runtime.go` and `internal/labsqlite/execution.go` for the durable event boundary.
7. `researchctl/cmd/researchctl/cmds/lab.go` for current reconnectable follow behavior.
8. `scraper/pkg/engine/scheduler/scheduler.go` for workflow event sources.
9. This document's Sections 5-9 before writing code.

Before implementation, answer these review questions:

- Which event path is observed, and which is committed?
- What happens when each subscriber is slow?
- Where is replay sourced after a process restart?
- Can an event leak source text or a provider credential?
- Can a listener error cause a provider retry?
- Can a dashboard command mutate workflow state without an audit event?
- Are unknown values absent rather than fabricated as zero?

## 21. References

### Local source

- `/home/manuel/code/wesen/go-go-golems/go-go-goja/modules/events/events.go`
- `/home/manuel/code/wesen/go-go-golems/go-go-goja/pkg/jsevents/manager.go`
- `/home/manuel/code/wesen/go-go-golems/go-go-goja/pkg/jsevents/watermill.go`
- `/home/manuel/code/wesen/go-go-golems/go-go-goja/pkg/runtimeowner/runner.go`
- `/home/manuel/code/wesen/go-go-golems/go-go-goja/pkg/doc/17-connected-eventemitters-developer-guide.md`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/scheduler/scheduler.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/types.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/runtime.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/processrunner/runner.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/internal/labsqlite/execution.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/cmds/lab.go`

### External source

- MDN, “Using server-sent events”: one-way EventSource, event IDs, and reconnection behavior.
- MDN, “WebSocket”: classic WebSocket has no built-in backpressure.
- Redis documentation, “Pub/Sub”: at-most-once delivery; disconnected consumers lose messages.
- Redis documentation, “Streams”: persisted stream model suitable for replay/consumer processing.
- Watermill documentation, “Publisher & Subscriber” and “Message”: publisher/subscriber abstraction and explicit ack/nack processing.
