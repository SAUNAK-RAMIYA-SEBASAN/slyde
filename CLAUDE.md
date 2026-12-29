# slyde

A small, cosy, offline monkeytype for the terminal. Go and Bubble Tea v2. GPL-3.0.

## Hard rules

1. **DO NOT PROCEED WITH ANYTHING UNTIL I SAY SO.** "I" is the user. Approval covers only the step the user approved.
   - Workers: a brief sent by the lead after the user's approval counts as the go-ahead for that brief only.
2. **Never run git**, not even read-only commands. The user does all git work. Give them the commands to copy.
3. **Edit only what you own.** Owners are listed in `CONTRACT.md`, section 1. `go.mod` belongs to the lead.
4. **Follow `CONTRACT.md` exactly.** If it is wrong or unclear, ask the lead. Do not work around it.
5. **Read `docs/ERRORS.md` before you start.** Add every real mistake and its fix, so it is not repeated.
6. **No deprecated APIs.** Check `docs/LIBRARIES.md`, then `go doc <package>.<name>` for the version in `go.mod`. Do not rely on memory; much of what is written online is for v1.
7. **No new dependency** without the lead's approval.
8. No network code, no `os/exec`, no cgo in slyde.
9. **Run one heavy job at a time**: tests, race tests, builds, code checkers or screen recording. This counts for all workers together. Check free memory first, and limit the processor use: `GOMAXPROCS=2 go test -p 1 ./...`.

## Where things are

| File | What it is |
|---|---|
| `PLAN.md` | what we are building, the steps, and where we are |
| `CONTRACT.md` | exact APIs, numbers and edge cases |
| `docs/UI.md` | screen layouts and colours |
| `docs/LIBRARIES.md` | library versions, correct usage, traps |
| `docs/ERRORS.md` | mistakes made and how they were fixed |

## Commands

```
go build -o slyde.exe .     # on macOS and Linux: -o slyde
go vet ./...
go test ./...
go test -race ./internal/sound ./internal/store ./internal/errlog
go test -fuzz=FuzzEngine -fuzztime=30s -fuzzminimizetime=1x ./internal/engine
go test -fuzz=FuzzClean -fuzztime=30s -fuzzminimizetime=1x ./internal/source
gofmt -l .
```

Set `SLYDE_HOME` to a temporary folder when running slyde in tests, so the user's settings and bests are never touched.

## Style

- Simple code over clever code. Small functions. Comments say why, not what.
- Wrap errors with what was being done: `fmt.Errorf("save settings: %w", err)`.
- Text on screen is lower case and short.
- Only the terminal's own 16 colours, and only through `internal/ui/theme`.
- Report honestly. If a test fails or you skipped something, say so.
