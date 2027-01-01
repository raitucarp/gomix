# Configuration

Kettle reads `kettle.toml` at the root of the project. Each table is a
task: its command, and the tasks it needs first.

```toml
[build]
run = "go build ./..."

[test]
run = "go test ./..."
needs = ["build"]

[tidy]
run = "gofmt -w ."
```

## Keys

| Key     | Meaning                                 |
| ------- | --------------------------------------- |
| `run`   | The command to run, through the shell.  |
| `needs` | Tasks to run first, each once.          |
| `dir`   | The folder to run in, from the project. |

A task that fails stops the tasks that need it. See the
[commands](/commands/) for running them.
