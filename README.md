# jmerge

jmerge folds JSONL shards into a single stream with one record per key. The
record with the newest `updated_at` timestamp wins; when neither side has a
parseable timestamp the later line wins, so pass shards oldest first.

Build and merge a batch of parts:

    go build -o jmerge . && ./jmerge parts/*.jsonl --key id

`--time-field ""` disables timestamp comparison and keeps the last line per
key. `--sort` emits records ordered by key and `--stats` prints counters.

Bad lines never stop the merge: they are reported as `file:line` on stderr,
counted in `no_key` or `invalid`, and skipped. Memory is bounded by the number
of distinct keys, not by the size of the shards.

Tests: `go test ./...`.
