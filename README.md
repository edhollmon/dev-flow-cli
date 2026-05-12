# flow

![flow header](assets/header.png)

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

### Project commands

Manage projects within a team. Projects can optionally be associated with a repository URL. All project commands default to the default team if `--team` is not specified.

| Command | Description |
|---|---|
| `flow project add <name>` | Add a project to a team |
| `flow project list` | List all projects in a team |
| `flow project remove <name>` | Remove a project from a team |

**Examples**

```bash
# Add a project to the default team
flow project add my-service

# Add a project with a repo URL
flow project add my-service --repo https://github.com/org/my-service

# Add a project to a specific team
flow project add my-service --team backend

# List projects in the default team
flow project list

# List projects in a specific team
flow project list --team backend

# Remove a project from the default team
flow project remove my-service
```

## Requirements

- Go 1.25+

## License

See [LICENSE](dev-flow-cli/LICENSE).
