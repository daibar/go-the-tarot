# Go the Tarot

A Go tarot reader with simple text and rich animated card views.
It runs in a terminal and in a browser. The rich browser view uses WebAssembly.

## Commands

- Run the terminal reader after building with `./gtarot`.
- Run the web reader locally with `make serve` (port 8000, requires Python 3).
- Test with `make test` for Go and `make test-web` for browser logic (requires Node).
- Build with `make build` for the terminal binary and `make web` for static files in `dist/`. Use Go 1.22 or later.

## Layout

- `main.go`, `ui.go`, `rich.go`, and `term.go` handle the terminal reader.
- `deck.go`, `notes.go`, and `spread.go` load the embedded deck and guide from `assets/` and deal spreads.
- `internal/scene/` draws the rich table for the terminal and the browser. `cmd/web/main.go` is the WebAssembly entry point.
- `web/` holds both browser views. `webdata.go` generates their deck and guide data.
- `internal/save/` and `web/reading.js` share a save format and test fixture.

## Gotchas

- Put flags before the question and write boolean values with an equals sign. In `-reversals false`, the word `false` starts the question and later flags are ignored.
- Raw terminal input uses `stty`. Piped input is read a line at a time.
- The guide must cover all 78 cards and match the deck table. Card 21 is spelled Judgement.

## Rules

House rules: `AGENTS.md` in the owner's private `agent-ops` repository. Read them first if you can.

- Change the save format in both `internal/save/save.go` and `web/reading.js` together. Preserve unreadable saves and saves with unknown versions.
- Deal worldbuilding NPCs last and preserve the original order when opening older readings that dealt them second.

Claude low: from 80% of Claude's 5-hour or weekly limit, Claude does only critical tasks and tells the owner; other work goes to an agent allowed to see it, or waits.
On agent-box, `lowstate.py` in the dashboard repo's `usage/` shows the state; elsewhere use `/usage`.
