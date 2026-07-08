# evalq

A Go CLI for queueing RPC endpoint evaluation cases by priority.

```
go run . add cases.ini --prio 5
go run . run --limit 10
go run . stats
```

State is stored in `.evalq/queue.json`.
