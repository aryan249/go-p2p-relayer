# Go P2P Relayer Network

A leader-based peer-to-peer relayer network built in Go using [libp2p](https://libp2p.io/). The network elects a leader to match trading orders, broadcasts matches to validators for verification, and submits settlements once a 2/3 supermajority of signatures is collected.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                        P2P Relayer Network                         │
│                                                                     │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐          │
│  │   Relayer A   │    │   Relayer B   │    │   Relayer C   │          │
│  │   (Leader)    │    │  (Validator)  │    │  (Validator)  │          │
│  │              │    │              │    │              │          │
│  │ ┌──────────┐ │    │              │    │              │          │
│  │ │ Matching │ │    │              │    │              │          │
│  │ │  Engine  │ │    │              │    │              │          │
│  │ └────┬─────┘ │    │              │    │              │          │
│  │      │       │    │              │    │              │          │
│  │  Broadcast   │───▶│  Verify +    │    │  Verify +    │          │
│  │  MatchedOrder│    │  Sign        │    │  Sign        │          │
│  │      │       │◀───│  Signature   │◀───│  Signature   │          │
│  │      │       │    │              │    │              │          │
│  │ ┌────┴─────┐ │    │              │    │              │          │
│  │ │Aggregator│ │    │              │    │              │          │
│  │ │ (2/3 ✓)  │ │    │              │    │              │          │
│  │ └────┬─────┘ │    │              │    │              │          │
│  │      │       │    │              │    │              │          │
│  │  Settlement  │    │              │    │              │          │
│  └──────────────┘    └──────────────┘    └──────────────┘          │
│                                                                     │
│  Communication: GossipSub (libp2p-pubsub)                          │
│  Discovery: DHT (Kademlia) + mDNS (local)                         │
└─────────────────────────────────────────────────────────────────────┘
```

## Message Flow

```
1. Orders arrive via GossipSub → TopicOrders
2. Leader collects orders in an in-memory order pool
3. Matching engine (goroutines) pairs buy/sell orders by price-time priority
4. Leader broadcasts MatchedOrders → TopicMatched
5. Validators verify the match (pair, price, amounts) and sign it
6. Validators broadcast OrderSignatures → TopicSignatures
7. Leader aggregates signatures
8. When ≥ 2/3 of validators have signed → submit to settlement
9. Settlement record persisted to PostgreSQL
```

## How 2/3 Signature Threshold Works

The network requires a **supermajority (2/3 + 1)** of validators to sign a matched order before it can be settled. This ensures Byzantine fault tolerance:

- With `N` total validators, the threshold is `ceil(2N/3)`
- For 3 nodes: need 2 signatures
- For 4 nodes: need 3 signatures
- For 6 nodes: need 4 signatures

The leader node also validates and signs, counting toward the threshold. If a validator disagrees with a match, it simply does not sign, preventing settlement.

## Leader Election

Leaders are elected **deterministically** without coordination:

```
leader = sorted_peers[sha256(epoch || sorted_peer_ids) % N]
```

Every node computes the same hash from the epoch number and the sorted set of known peers. This means:
- No Raft/Paxos overhead
- All nodes agree on the leader without communication
- Leader rotates each epoch (configurable, default 30s)
- If the leader goes offline, the next epoch elects a new one

## Design Decisions

| Decision | Rationale |
|----------|-----------|
| **Leader-based matching** | Avoids order matching conflicts between peers. One node matches, others verify — clean separation of concerns. |
| **2/3 threshold** | Standard BFT threshold. Tolerates up to 1/3 byzantine/offline nodes while ensuring consensus. |
| **libp2p** | Production-grade P2P networking stack. GossipSub for efficient message propagation, Kademlia DHT for decentralized peer discovery, mDNS for local dev. |
| **Deterministic leader election** | No consensus protocol overhead. Sufficient when all peers have the same view of the network via DHT. |
| **Channel-based architecture** | Internal services communicate via Go channels, enabling decoupled, testable components with natural backpressure. |
| **Semaphore-based worker pool** | Buffered channels as counting semaphores — idiomatic Go, no external dependencies, provides backpressure. |

## Project Structure

```
├── cmd/relayer/         # Application entrypoint
├── cli/                 # Cobra CLI commands (start, publish-order, peers)
├── internal/
│   ├── config/          # YAML config with viper
│   ├── node/            # libp2p host, DHT, mDNS, connection gater
│   ├── pubsub/          # GossipSub broker, topics, message dispatcher
│   ├── types/           # Order, MatchedOrder, Envelope, Signature types
│   ├── leader/          # Deterministic leader election and state
│   ├── matching/        # Order pool and matching engine
│   ├── validator/       # Order verification, signing, signature aggregation
│   ├── settlement/      # Settlement submission
│   ├── worker/          # Goroutine pool with semaphore backpressure
│   ├── store/           # PostgreSQL persistence (pgx)
│   └── relay/           # Top-level orchestrator wiring all services
├── config/              # Default YAML config
├── testutil/            # Test helpers and fixtures
└── .github/workflows/   # CI pipeline
```

## Getting Started

### Prerequisites

- Go 1.22+
- PostgreSQL 16+ (optional — runs without DB)

### Build

```bash
make build
```

### Run a Single Node

```bash
# Without database (orders stored in-memory only)
./bin/relayer start

# With custom config
./bin/relayer start --config config/config.yaml
```

### Multi-Node Local Setup

**Terminal 1 — Node A (port 9000):**
```bash
./bin/relayer start --config config/config.yaml
# Note the output: peer_id=12D3KooW... addrs=[/ip4/...]
```

**Terminal 2 — Node B (port 9001):**
Create `config-b.yaml`:
```yaml
listen_addrs:
  - "/ip4/0.0.0.0/tcp/9001"
bootstrap_peers:
  - "/ip4/127.0.0.1/tcp/9000/p2p/<PEER_ID_OF_NODE_A>"
enable_mdns: true
```
```bash
./bin/relayer start --config config-b.yaml
```

**Terminal 3 — Node C (port 9002):**
```yaml
listen_addrs:
  - "/ip4/0.0.0.0/tcp/9002"
bootstrap_peers:
  - "/ip4/127.0.0.1/tcp/9000/p2p/<PEER_ID_OF_NODE_A>"
enable_mdns: true
```
```bash
./bin/relayer start --config config-c.yaml
```

For local development, mDNS is enabled by default, so nodes on the same LAN will auto-discover each other without bootstrap peers.

### Publish a Test Order

```bash
# Buy order
./bin/relayer publish-order --pair ETH/USDC --side buy --price 1000 --amount 10

# Sell order
./bin/relayer publish-order --pair ETH/USDC --side sell --price 990 --amount 10
```

### Check Connected Peers

```bash
./bin/relayer peers
```

## Configuration

| Field | Default | Description |
|-------|---------|-------------|
| `listen_addrs` | `/ip4/0.0.0.0/tcp/9000` | libp2p listen addresses |
| `bootstrap_peers` | `[]` | Bootstrap peer multiaddrs for DHT |
| `database_url` | `postgres://relayer:relayer@localhost:5432/relayer` | PostgreSQL connection string |
| `log_level` | `info` | Log level (debug, info, warn, error) |
| `enable_mdns` | `true` | Enable mDNS local discovery |
| `matching_interval` | `5s` | How often the leader runs the matching engine |
| `threshold_numerator` | `2` | Signature threshold numerator |
| `threshold_denominator` | `3` | Signature threshold denominator |
| `max_concurrent_workers` | `100` | Max concurrent goroutines for order processing |
| `epoch_duration` | `30s` | Leader election epoch duration |

All config values can be overridden with environment variables prefixed with `RELAYER_` (e.g., `RELAYER_LOG_LEVEL=debug`).

## Docker

```bash
# Start relayer + PostgreSQL
docker-compose up -d

# Build image only
make docker-build
```

## Testing

```bash
# Run all tests
make test

# Run with coverage report
make test-coverage

# Lint
make lint
```

## CI/CD

GitHub Actions pipeline (`.github/workflows/ci.yml`):
1. **Lint** — golangci-lint
2. **Test** — `go test -race` with PostgreSQL service container
3. **Build** — compile binary

## License

MIT
