# Sokoban

The classic box-pushing puzzle, in your terminal. Push every box onto a goal.
You can't pull, and you can only push one box at a time.

- 201 levels by David W. Skinner: Microban (small and gentle) and Sasquatch (a
  serious challenge), all unlocked from the start
- Tiles that grow to fill your terminal; every level fits in 80×24
- Smooth animation that never holds up your next move
- Unlimited undo, even of a restart
- Remembers the levels you've solved and your best results

## Install

With Go 1.27 or later:

```sh
go install github.com/jamesjoshuahill/sokoban@latest
```

Or run it from a clone with `go run .`

## Keys

| Key | Action |
|---|---|
| Arrows, `WASD` or `HJKL` | Move |
| `u` or backspace | Undo |
| `r` | Restart the level |
| `n` / `p` | Next / previous level |
| `esc` | Back |
| `?` | Help |
| `q` | Quit |

Unfinished levels are kept while the game is open, so you can switch between
them freely.

## Options

- `--no-animation` turns off animation
- `NO_COLOR=1` turns off colour; every piece also has its own shape

Progress is saved in `sokoban/progress.json` in your configuration folder:
`~/Library/Application Support` on macOS, `~/.config` on Linux and `%AppData%`
on Windows.

## Development

```sh
go test ./...
```

`internal/game` holds the rules, `internal/levels` the level sets,
`internal/progress` the save file and `internal/ui` the
[Bubble Tea](https://github.com/charmbracelet/bubbletea) interface.

## Licence

The code is under the [MIT licence](LICENSE). The levels belong to David W.
Skinner and have their own terms: see [CREDITS.md](CREDITS.md).
