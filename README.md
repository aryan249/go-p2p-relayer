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
