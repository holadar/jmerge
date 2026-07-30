# jmerge

jmerge folds JSONL shards into one stream with a single record per key. The
newest `updated_at` timestamp wins; without timestamps the later line wins.

    go build -o jmerge . && ./jmerge parts/*.jsonl --key id

Bad lines are reported on stderr and skipped. Tests: `go test ./...`.
