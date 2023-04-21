# Go P2P Relayer Network

A leader-based peer-to-peer relayer network built in Go using [libp2p](https://libp2p.io/). The network elects a leader to match trading orders, broadcasts matches to validators for verification, and submits settlements once a 2/3 supermajority of signatures is collected.

## Architecture

```
Leader Node              Validator Nodes
+-----------+            +-----------+
| Matching  | ---------> | Verify    |
| Engine    | <--------- | + Sign    |
| Aggregate |            |           |
| Submit    |            |           |
+-----------+            +-----------+
```

## Message Flow

1. Orders arrive via GossipSub
2. Leader collects orders in memory
3. Matching engine pairs buy/sell by price-time priority
4. Leader broadcasts MatchedOrders
5. Validators verify and sign
6. Leader aggregates signatures
7. When >= 2/3 signed -> settlement

## How 2/3 Signature Threshold Works

The network requires a supermajority (2/3 + 1) of validators to sign a matched order before settlement.

- With N validators, threshold is ceil(2N/3)
- For 3 nodes: need 2 signatures
- For 6 nodes: need 4 signatures

## Leader Election

Deterministic election without coordination:

```
leader = sorted_peers[sha256(epoch || sorted_peer_ids) % N]
```

All nodes compute the same result. Leader rotates each epoch.

## Design Decisions

| Decision | Rationale |
|----------|-----------|
| Leader-based matching | Avoids conflicts. One node matches, others verify. |
| 2/3 threshold | Standard BFT. Tolerates up to 1/3 byzantine nodes. |
| libp2p | Production-grade P2P. GossipSub + Kademlia DHT. |
| Deterministic election | No consensus overhead. |
| Channel-based architecture | Decoupled, testable components. |

## Getting Started

### Prerequisites
- Go 1.22+
- PostgreSQL 16+ (optional)

### Build
```bash
make build
```

### Run
```bash
./bin/relayer start
```

## Multi-Node Local Setup

Terminal 1:
```bash
./bin/relayer start --config config/config.yaml
```

Terminal 2:
```bash
./bin/relayer start --config config-b.yaml
```

mDNS auto-discovers peers on the same LAN.
