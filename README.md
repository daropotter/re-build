# re-build

A pseudo-3D engine written in Go, in the spirit of the Build engine behind
Duke Nukem 3D. Built step by step, one commit per step, as a learning project.

## Requirements

- Go 1.25+
- macOS, Linux or Windows (Ebitengine needs a graphics context)

## Run

```bash
go run .
```

## Controls

| Key            | Action                  |
| -------------- | ----------------------- |
| Arrow keys / WASD | Move and turn        |
| Q / E          | Strafe left / right     |
| Space          | Play a placeholder sound |
| Escape         | Quit                    |

## Progress

Every commit is a self-contained step. Read the log to follow the build:

```bash
git log --oneline
```
