# flow

A CLI tool for managing development teams and their projects, built with Go and [Cobra](https://github.com/spf13/cobra).

`flow` lets you organize and track your development teams and their associated projects and repositories — all from the terminal. State is persisted locally so your configuration carries across sessions.

## Installation

```bash
git clone https://github.com/edhollmon/dev-flow-cli.git
cd dev-flow-cli
go build -o flow .
```

Move the binary somewhere on your `$PATH`:

```bash
mv flow /usr/local/bin/flow
```

## Usage

```
flow [command]
```

### Team commands

Manage teams within `flow`. Each team acts as a namespace for organizing projects and repositories.

| Command | Description |
|---|---|
| `flow team add` | Add a new team |
| `flow team list` | List all teams |
| `flow team remove` | Remove a team and its projects |
| `flow team set-default` | Set the default team context |

**Examples**

```bash
# Add a new team
flow team add my-team

# List all teams (shows which is default)
flow team list

# Set the default team
flow team set-default my-team

# Remove a team
flow team remove my-team
```

## Requirements

- Go 1.25+

## License

See [LICENSE](dev-flow-cli/LICENSE).
