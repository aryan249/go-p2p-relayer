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
