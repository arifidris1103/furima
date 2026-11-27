# Furima フリマ

[![CI](https://github.com/arifidris1103/furima/actions/workflows/ci.yml/badge.svg)](https://github.com/arifidris1103/furima/actions/workflows/ci.yml)

A small C2C marketplace backend in Go, modelled on apps like Mercari. Three gRPC services sell one-of-a-kind used items **without ever selling one twice**, **charge each buyer exactly once**, and **pay the seller only after the buyer confirms the item arrived**.

> **Status: in progress.** The design in this README is complete. The code is being built in six weekly milestones (see the [roadmap](#roadmap)), and the [results](#results) table gets real numbers once they are measured.

## Why this project

Listing items and placing orders is the easy part of a marketplace. The hard part is everything that can go wrong in between:

- Two buyers press **Buy** on the same item at the same moment.
- The buyer's app retries after a network blip.
- The payment provider times out, goes down, or sends the same webhook twice.
- A service crashes after saving a change but before telling anyone about it.
- Someone tests stolen cards, or buys their own items from a second account to cash them out.

Furima is built around those cases. Each one has a mechanism in the design and a test that proves it (see [What happens when things break](#what-happens-when-things-break)).

## Architecture

```mermaid
flowchart LR
    cli["furima CLI<br/>grpcurl · k6"]
    psp["fake PSP<br/>chaos flags"]

    subgraph cluster["Kubernetes (kind) or Docker Compose"]
        envoy["Envoy<br/>edge proxy"]
        order["<b>order-svc</b><br/>orders + checkout<br/>order_db"]
        listing["<b>listing-svc</b><br/>items for sale<br/>listing_db"]
        payment["<b>payment-svc</b><br/>payments · ledger · risk<br/>payment_db"]
        nats[("NATS JetStream")]
    end

    cli -- "gRPC + JWT" --> envoy
    envoy -- "ListingService" --> listing
    envoy -- "OrderService" --> order
    order -- "ReserveListing" --> listing
    order -- "Create / CancelPayment" --> payment
    payment -- "POST /charges" --> psp
    psp -. "signed webhooks" .-> payment
    order <-. "order.* out<br/>payment.* in" .-> nats
    payment <-. "payment.* out<br/>order.completed in" .-> nats
    nats -. "order.paid<br/>order.cancelled" .-> listing
```

Solid arrows are gRPC or HTTPS calls on the request path. Dotted arrows are events through NATS, plus the PSP's webhooks.

- **Each service owns its data.** One Postgres server holds three databases, and each service's database user can only connect to its own. Services share nothing except gRPC calls and events.
- **The request path is synchronous gRPC.** `PlaceOrder` reserves the item and starts the payment, then returns. The charge result arrives later.
- **Everything after the charge travels as events.** Each event is written to an outbox table in the same transaction as the change it describes, then relayed to NATS JetStream, so a crash can't lose it. Each consumer records event IDs in an inbox table, so a duplicate delivery changes nothing.
- **Envoy is the only way in.** It routes by gRPC service name and only knows `ListingService` and `OrderService`, so internal services such as `ListingInternalService` can't be called from outside.
- **Observability.** Every service sends traces to Jaeger over OTLP and exposes Prometheus metrics. Trace context rides inside events, so one purchase shows up as one trace across all three services.

### Services

| Service | Owns | Exposes | Tables |
|---|---|---|---|
| **listing-svc** | items for sale | `ListingService` (public): CreateListing, GetListing, ListListings<br>`ListingInternalService`: ReserveListing | `listings`, `inbox` |
| **order-svc** | orders and the checkout flow | `OrderService` (public): PlaceOrder, GetOrder, ListMyOrders, MarkShipped, ConfirmReceipt | `orders`, `outbox`, `inbox` |
| **payment-svc** | payments, the PSP connection, fraud checks, the ledger | `PaymentInternalService`: CreatePayment, GetPayment, CancelPayment, ListHeldPayouts, ReviewPayout<br>`POST /webhooks/psp`, signature checked before anything else | `payments`, `psp_events`, `risk_assessments`, `ledger_entries`, `outbox`, `inbox` |
| **fake PSP** | a stand-in card processor | `POST /charges`, `GET /charges/{id}`, cancel, refund, and HMAC-signed webhooks | in memory |

The API contracts are in [`proto/furima`](proto/furima). Each service's schema is in its `migrations/` folder.

### One purchase, start to finish

```mermaid
sequenceDiagram
    actor B as Buyer (CLI)
    participant O as order-svc
    participant L as listing-svc
    participant P as payment-svc
    participant S as fake PSP
    participant N as NATS

    Note over B,N: Request path (the CLI waits for this part)
    B->>O: PlaceOrder(listing_id) with idempotency key K
    O->>O: INSERT order CREATED, UNIQUE(buyer_id, K)
    O->>L: ReserveListing(listing_id, order_id)
    L->>L: UPDATE listings ... WHERE status = 'ON_SALE'
    L-->>O: price and seller, or FAILED_PRECONDITION
    O->>O: CREATED to PENDING_PAYMENT
    O->>P: CreatePayment(order_id, amount)
    P->>P: risk check 1
    P->>S: POST /charges with Idempotency-Key
    S-->>P: 202 accepted
    P-->>O: payment PENDING
    O-->>B: PENDING_PAYMENT (the CLI polls GetOrder)

    Note over B,N: After the response (webhook and events)
    S->>P: webhook charge.succeeded (event E)
    P->>P: one tx: record E in psp_events, PENDING to SUCCEEDED, outbox
    P->>N: payment.succeeded
    N->>O: payment.succeeded (may arrive twice)
    O->>O: one tx: inbox, PENDING_PAYMENT to PAID, outbox
    O->>N: order.paid
    N->>L: order.paid, so the listing becomes SOLD

    Note over B,N: Days later (seller ships, buyer confirms)
    B->>O: ConfirmReceipt, after the seller calls MarkShipped
    O->>N: order.completed
    N->>P: order.completed
    P->>P: risk check 2, then the ledger pays the seller
```

`PlaceOrder` returns as soon as the payment exists, so the CLI polls `GetOrder` until the order is `PAID` or `CANCELLED`.

### State machines

Every arrow below is one conditional `UPDATE … WHERE state = '<from>'`. When it changes 0 rows, another request already moved the record, and the code treats that as the answer rather than as an error.

**Listing** (`listings.status`). Only `ReserveListing` can take an item off sale.

```mermaid
stateDiagram-v2
    direction LR
    [*] --> ON_SALE: CreateListing
    ON_SALE --> RESERVED: ReserveListing
    RESERVED --> SOLD: order.paid
    RESERVED --> ON_SALE: order.cancelled
    SOLD --> [*]
```

**Order** (`orders.state`)

```mermaid
stateDiagram-v2
    direction LR
    [*] --> CREATED: PlaceOrder
    CREATED --> PENDING_PAYMENT: item reserved
    CREATED --> CANCELLED: already sold
    PENDING_PAYMENT --> PAID: payment.succeeded
    PENDING_PAYMENT --> CANCELLED: payment.failed or sweeper timeout
    PAID --> SHIPPED: MarkShipped
    SHIPPED --> COMPLETED: ConfirmReceipt
    COMPLETED --> [*]
    CANCELLED --> [*]
```

**Payment** (`payments.state`). Risk check 1 runs in `CreatePayment`, check 2 when `order.completed` arrives.

```mermaid
stateDiagram-v2
    direction LR
    [*] --> PENDING: CreatePayment
    PENDING --> SUCCEEDED: charge.succeeded
    PENDING --> FAILED: charge.failed or risk block
    PENDING --> CANCELLED: CancelPayment
    CANCELLED --> REFUNDED: late success, auto refund
    SUCCEEDED --> PAID_OUT: order.completed, low risk
    SUCCEEDED --> PAYOUT_HELD: order.completed, risky
    PAYOUT_HELD --> PAID_OUT: approve
    PAYOUT_HELD --> REFUNDED: reject
```

### Events

| Subject | Stream | Published by | Consumed by | Effect |
|---|---|---|---|---|
| `payment.succeeded` | `PAYMENTS` | payment-svc | order-svc | `PENDING_PAYMENT` → `PAID` |
| `payment.failed` | `PAYMENTS` | payment-svc | order-svc | `PENDING_PAYMENT` → `CANCELLED` |
| `order.paid` | `ORDERS` | order-svc | listing-svc | `RESERVED` → `SOLD` |
| `order.cancelled` | `ORDERS` | order-svc | listing-svc | `RESERVED` → `ON_SALE`, only if this order holds the item |
| `order.completed` | `ORDERS` | order-svc | payment-svc | risk check 2, then payout or `PAYOUT_HELD` |

- **Delivery is at least once.** Each service has one durable consumer with a 30 s ack wait and at most 5 deliveries. After the 5th failure the message is copied to a `DLQ` stream and acknowledged, so one bad event can't block the rest.
- **Duplicates are expected and harmless.** The relay sets `Nats-Msg-Id` to the event ID, so JetStream drops copies inside its 2-minute window, and the inbox table catches anything outside it.
- **Payloads are Protobuf** messages from [`events.proto`](proto/furima/events/v1/events.proto). Each event carries the order ID and the original request's `traceparent` as headers.

## What happens when things break

Each row is a test you can run, and the fake PSP's chaos flags make the payment rows happen on demand.

| What goes wrong | What the system does | Test that proves it |
|---|---|---|
| Two buyers press Buy on the same item at once | One conditional `UPDATE` lets exactly one order reserve the item. The other gets `FAILED_PRECONDITION` and its order is cancelled. | 100 goroutines buy one item against real Postgres (testcontainers-go, `go test -race`): exactly 1 order reaches `PENDING_PAYMENT`. |
| The CLI retries `PlaceOrder` after a network blip | `UNIQUE(buyer_id, idempotency_key)` returns the existing order. `ReserveListing` and `CreatePayment` are keyed by order ID, so repeating them changes nothing. | Send the same key 5 times at once: 1 order, 1 payment, 1 PSP charge. |
| The PSP call times out | A timeout means "unknown", not "failed". The payment stays `PENDING`, retries reuse the same `Idempotency-Key`, and the sweeper asks the PSP for the real status if no webhook arrives. | `TIMEOUT_RATE=0.3` under load: every order ends `PAID` or `CANCELLED`, and PSP charges equal paid orders. |
| The PSP is down | After repeated failures the circuit breaker opens, so `CreatePayment` fails fast instead of stacking 2-second waits. The order is cancelled and the item goes back on sale. | Stop the fake PSP during a k6 run: the breaker metric flips and p99 latency stays flat. |
| The PSP sends a webhook twice, or out of order | The `psp_events(event_id)` primary key rejects the copy inside the same transaction. Transitions the state machine doesn't allow are logged and ignored. | `DUPLICATE_WEBHOOK_RATE=0.5`: each completed order has exactly one set of ledger entries. |
| A service crashes after committing but before publishing | The event is already in the outbox, so the relay publishes it after the restart. It may go out twice, which consumers handle. | `kill -9` a service during a k6 run: no outbox row stays unpublished and no order is stuck. |
| NATS delivers an event twice | The inbox insert and the state-guarded `UPDATE` make the second delivery a no-op. | Publish every event twice in a test: row counts and states don't change. |
| The payment never resolves | Every 30 s the sweeper takes orders unpaid for 15 minutes (`FOR UPDATE SKIP LOCKED`, so two replicas never take the same rows) and calls `CancelPayment`, which returns the true final state. | Shorten the timeout in a test and drop every webhook. |
| The success webhook arrives after the sweeper cancelled | payment-svc refunds the late charge, and order-svc never sees `payment.succeeded` for a cancelled order. | `WEBHOOK_DELAY_MAX` above the sweeper timeout: every late charge ends `REFUNDED`. |
| Someone tests stolen cards | Risk check 1 blocks the 4th attempt after 3 failures in 10 minutes, before the PSP is called. | Make the PSP fail every charge for one buyer: the 4th attempt is blocked and the PSP's charge count doesn't move. |
| A seller buys their own item from a second account | Risk check 2 sees repeated trades between the same pair and holds the payout. | 3 completed orders between one pair: the 3rd payout waits in `PAYOUT_HELD` until an admin approves it. |

## Fraud checks

payment-svc scores every payment twice. Each outcome reuses a path the system already has, so order-svc and listing-svc need no fraud code.

- **Check 1, before the charge** (inside `CreatePayment`). A score of 80 or more blocks the payment with reason `risk_blocked`, and the normal `payment.failed` path cancels the order. A score from 50 to 79 lets the charge through but flags the payout for review.
- **Check 2, before the payout** (when `order.completed` arrives). A score of 50 or more, or a flag from check 1, sends the payout to `PAYOUT_HELD`. An admin approves or rejects it with `furima admin payouts`.

| Rule | Signal | Checked at | Points |
|---|---|---|---|
| Card testing | 3 or more failed payments by this buyer in the last 10 minutes | charge | 80 |
| Velocity | 5 or more purchases by this buyer in the last hour | charge | 30 |
| New account, big spend | account younger than 24 hours and amount of ¥30,000 or more | charge | 40 |
| Repeat pair | this buyer and seller completed 3 or more orders in 7 days | payout | 50 |
| Price outlier | price more than 5× the category's median | both | 25 |

- **Rules are pure functions** of the buyer's recent activity, so table-driven tests need no database. The engine sits behind a `Scorer` interface, so a trained model could replace it later without touching payment logic.
- **Every decision is saved** in `risk_assessments` with the score, the rules that fired and the rules version, so "why was this blocked?" always has an answer.
- **Fraud checks can't break checkout.** Each check gets 30 ms. If it errors or runs out of time, payments under ¥10,000 are allowed and larger ones go to review.

## Money

Yen has no minor unit, so every amount is a whole-yen `BIGINT` and there is no floating point or rounding anywhere. The ledger is double-entry: every transaction's entries sum to zero, and a test checks that the `ledger_unbalanced` view stays empty.

For a ¥3,000 item with Furima's 10% fee:

| When | Account | Amount |
|---|---|---|
| The charge succeeds | `psp_clearing` | −¥3,000 |
| | `escrow` | +¥3,000 |
| The buyer confirms receipt | `escrow` | −¥3,000 |
| | `seller:bob` | +¥2,700 |
| | `fees` | +¥300 |

## Design decisions

**Why NATS JetStream and not Kafka?** The event volume is small, and the consumers need per-message acknowledgement, retries and a dead-letter limit. JetStream gives all of that in one small Go binary that runs comfortably on a laptop next to everything else. With very high volume, months of retention or many teams reading the same streams, Kafka would fit better, and the outbox and inbox code would stay the same.

**Why no Redis?** Postgres already does every job Redis usually gets in a system like this. The conditional `UPDATE` replaces a lock, and unlike a Redis lock it can't expire while a slow request is still working. A unique constraint replaces an idempotency-key cache, and it commits in the same transaction as the order. JWTs need no session store. A cache only earns its place once a load test shows a bottleneck.

**Why an outbox instead of publishing directly?** The database and NATS are two separate systems, and a crash between writing to one and the other loses an event or announces a change that never happened. Saving the event in the same transaction as the change, then relaying it, makes "the change is saved" and "the event will be sent" the same fact.

**Why a fake payment provider?** Real PSP sandboxes don't let you make them time out, fail or send duplicate webhooks on demand, and the failure tests depend on exactly that. The fake PSP has chaos flags: `TIMEOUT_RATE`, `FAIL_RATE`, `DUPLICATE_WEBHOOK_RATE`, `WEBHOOK_DELAY_MAX` and `DOWN`.

**Why one Postgres server with three databases?** It keeps the laptop setup light while still enforcing ownership. Each service connects with its own database user, which can't open the other databases, and Go's `internal/` rule stops one service importing another's store code.

**Why a CLI and no web front end?** It's the quickest way to watch the backend work. `furima buy` creates an idempotency key, places the order and waits for the result, and `furima demo race` sends 100 buyers at one item.

## Tech stack

| Area | Choice |
|---|---|
| Language | Go 1.27 |
| APIs | gRPC and Protobuf, managed with buf |
| Data | PostgreSQL 18, pgx, sqlc, goose migrations |
| Events | NATS JetStream |
| Edge | Envoy |
| Payments | fake PSP with chaos flags, mercari/go-circuitbreaker |
| Auth | dev JWTs checked by a gRPC interceptor |
| Observability | OpenTelemetry → Jaeger, Prometheus |
| Testing | `go test -race`, testcontainers-go, k6 |
| Deployment | Docker Compose, kind and kustomize |
| CI | GitHub Actions: buf lint, golangci-lint, `go test -race` |

## Repository layout

```
furima/
├── Makefile                  # `make` lists every target
├── go.mod                    # one module: github.com/arifidris1103/furima
├── buf.yaml                  # proto module and lint rules
├── buf.gen.yaml              # protoc-gen-go + protoc-gen-go-grpc → gen/go
├── .golangci.yml
├── .github/workflows/ci.yml  # buf lint, golangci-lint, go test -race
│
├── proto/furima/             # API contracts
│   ├── listing/v1/listing.proto    # ListingService + ListingInternalService
│   ├── order/v1/order.proto        # OrderService
│   ├── payment/v1/payment.proto    # PaymentInternalService
│   └── events/v1/events.proto      # order.* and payment.* payloads
├── gen/go/                   # generated by `make gen`, never edited by hand
│
├── services/
│   ├── listing/
│   │   ├── main.go           # wiring only: config, DB, gRPC server, consumer, shutdown
│   │   ├── sqlc.yaml
│   │   ├── migrations/       # goose migrations for listing_db
│   │   └── internal/
│   │       ├── handler/      # gRPC in and out, errors → status codes
│   │       ├── service/      # business rules, plus the 100-buyer race test
│   │       ├── store/        # queries.sql + sqlc-generated code
│   │       └── consumer/     # order.paid → SOLD, order.cancelled → ON_SALE
│   ├── order/
│   │   ├── main.go · sqlc.yaml · migrations/
│   │   └── internal/
│   │       ├── handler/
│   │       ├── service/      # PlaceOrder and the order state machine
│   │       ├── client/       # gRPC clients for listing-svc and payment-svc
│   │       ├── store/
│   │       ├── consumer/     # payment.succeeded / payment.failed
│   │       └── sweeper/      # cancels orders unpaid after 15 minutes
│   └── payment/
│       ├── main.go · sqlc.yaml · migrations/
│       └── internal/
│           ├── handler/      # internal gRPC
│           ├── webhook/      # POST /webhooks/psp: signature check + dedupe
│           ├── service/      # the payment state machine
│           ├── ledger/       # double-entry transactions that sum to zero
│           ├── psp/          # PSP client: timeout, retries, circuit breaker
│           ├── risk/         # fraud rules and the Scorer interface
│           ├── store/
│           └── consumer/     # order.completed → risk check 2 → payout
│
├── pkg/                      # shared by two or more services
│   ├── outbox/               # write in the caller's transaction, relay to NATS
│   ├── inbox/                # skip events already processed
│   ├── broker/               # JetStream streams, subjects and consumer settings
│   ├── postgres/             # connection pool and migrations at startup
│   ├── authn/                # JWT check as a gRPC interceptor
│   └── telemetry/            # OpenTelemetry and Prometheus setup
│
├── cmd/furima/               # the CLI
├── tools/
│   ├── fakepsp/              # fake payment provider with chaos flags
│   └── devtoken/             # signs dev JWTs for `make tokens`
│
├── deploy/
│   ├── compose.yaml          # the whole stack for local development
│   ├── Dockerfile            # one image recipe for every Go binary
│   ├── postgres/init.sql     # three databases, one user each
│   ├── envoy/envoy.yaml      # routes only the public services
│   ├── prometheus/prometheus.yml
│   └── k8s/                  # kustomize: base/ + overlays/kind/
└── loadtest/checkout.js      # k6
```

## Getting started

You need Go 1.27 or newer, Docker, [buf](https://buf.build/docs/cli/installation/) and [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html). The later weeks also use kind, kubectl, k6 and grpcurl.

```sh
git clone https://github.com/arifidris1103/furima.git
cd furima
make gen      # generate Go code from the protos (buf) and the SQL queries (sqlc)
make up       # build the services and start the whole stack in Docker Compose
make tokens   # sign dev JWTs for alice, bob, carol and admin
make test     # run every test with the race detector
```

Once order-svc lands in week 2, a purchase looks like this:

```sh
furima login --as bob
furima listing create --title "iPhone 13 case" --price 1800
furima login --as alice
furima buy <listing-id>                      # places the order and waits until it's PAID
furima demo race <listing-id> --buyers 100   # 100 buyers at once, exactly 1 winner
```

| Port | What |
|---|---|
| 8080 | Envoy, the CLI's default `--addr` |
| 9091 · 9092 · 9093 | listing-svc · order-svc · payment-svc gRPC, for debugging |
| 8081 | payment-svc's PSP webhook |
| 8090 | fake PSP |
| 5432 | Postgres |
| 4222 · 8222 | NATS client · monitoring |
| 16686 | Jaeger UI |
| 9090 | Prometheus |

## Roadmap

- [ ] **Week 1: Listing service and the race test.** The buf module, listing-svc with migrations and `ReserveListing`, Postgres in Compose, and CI. *Done when the 100-goroutine purchase test passes in CI against real Postgres.*
- [ ] **Week 2: Orders with idempotency.** order-svc with `PlaceOrder` and the order state machine, the CLI, dev JWTs and Envoy. *Done when 5 retries with one key create one order, and buying a sold item returns `FAILED_PRECONDITION`.*
- [ ] **Week 3: Payments against a hostile PSP.** The fake PSP, payment-svc with signed webhooks and dedupe, timeouts, retries, the circuit breaker and the sweeper. *Done when, with `TIMEOUT_RATE=0.3` and `DUPLICATE_WEBHOOK_RATE=0.5`, every order ends `PAID` or `CANCELLED` and nobody is charged twice.*
- [ ] **Week 4: Events end to end.** Outbox, relay, JetStream streams, inbox consumers, shipping, confirmation and the ledger payout. *Done when `kill -9` on any service mid-checkout still lets every order finish, with the ledger summing to zero.*
- [ ] **Week 5: Run it like production.** Tracing across gRPC, the outbox and NATS, Prometheus metrics, kind with kustomize, and a k6 load test. *Done when one purchase is one trace across all three services and the results below are filled in.*
- [ ] **Week 6: Fraud checks.** The risk package with both checkpoints, `PAYOUT_HELD`, `ReviewPayout` and `furima admin payouts`. *Done when the card-testing test blocks the 4th attempt before the PSP sees it, and the repeat-pair test holds the 3rd payout.*

## Results

Measured with k6 against the kind cluster on a MacBook Air. Filled in during week 5.

| Measurement | Result |
|---|---|
| Race test: 100 buyers, 1 item | not measured yet |
| Checkout throughput | not measured yet |
| `PlaceOrder` p99 latency | not measured yet |
| Chaos run (`TIMEOUT_RATE=0.3`, `DUPLICATE_WEBHOOK_RATE=0.5`) | not measured yet |

## Related

**Furima Search** (planned) is a companion Python service that indexes Furima's listings for Japanese keyword and semantic search.

## Author

Arif Idris · [GitHub](https://github.com/arifidris1103) · [LinkedIn](https://www.linkedin.com/in/arif-idris03)
