# Rollback Replay

Show why retrying an insert after rollback can fail when the caller retains a generated ID.

**Go 1.22+** · Standard library · Retry state simulation

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a restored ID. To try your own data, send one JSON object to standard input.

```json
{"commits":[false,true],"restore":true}
```

The result is written to standard output.

```json
{"attempts":2,"id":"row-2","status":"committed"}
```

## How it works

Each boolean represents an attempted insert that either commits or rolls back. The simulator assigns a provisional ID before deciding the transaction outcome. Clearing the ID on rollback permits another attempt. Keeping the ID triggers an early rejection on a retry. This is an in-memory demonstration with no database connection.

Read [the implementation](replay_insert.go) and [the test cases](replay_insert_test.go) together. The tests also cover a stale ID, all attempts rolling back and an empty trace. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Replace the simulator with an interface and inject a fake transaction that fails after assigning an ID.
