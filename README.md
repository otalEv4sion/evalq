# evalq

A Go CLI for queueing RPC endpoint evaluation cases by priority and reporting processing throughput.

Each case line maps an id to an endpoint label:

```
block-height=node-a
```

Queue it, process a batch, then inspect throughput:

```
go run . add cases.ini --prio 5
go run . run --limit 10
go run . stats
```

State is stored in `.evalq/queue.json`. Use `--store` to point at another file.
