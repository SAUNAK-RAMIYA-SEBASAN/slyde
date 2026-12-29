# Library notes

Versions were the latest on 2026-12-28. APIs below were read from those exact versions with `go doc`.
To check anything else, run `go doc <package>.<name>` inside the project.

| Library | Version | Used for |
|---|---|---|
| `charm.land/bubbletea/v2` | v2.4.1 | the app loop, keys, mouse, cursor |
| `charm.land/lipgloss/v2` | v2.1.1 | colours, layout, layers |
| `charm.land/bubbles/v2` | v2.2.2 | text input in the palette |
| `charm.land/huh/v2` | v2.0.3 | settings page |
| `charm.land/log/v2` | v2.0.1 | error log |
| `github.com/ebitengine/oto/v3` | v3.5.1 | sound |
| `github.com/charmbracelet/x/ansi` | pulled in by lipgloss | removing escape codes from files |
| `golang.org/x/sys` | pulled in by Bubble Tea | making the console stdin again on Windows |
| `golang.org/x/text` | latest when `go.mod` is written | joining accents into single characters |
| `github.com/charmbracelet/x/exp/teatest/v2` | v2.0.0-20261227002145-8a6bb9717ece | tests only |

Import from `charm.land/...`. The `github.com/charmbracelet/...` paths for the main libraries are v1.

## Bubble Tea v2

- `View()` returns `tea.View`, not a string. Use `tea.NewView(s)`.
- Screen features are fields on the view, not program options or commands:
  - `AltScreen`, `ReportFocus`, `WindowTitle`
  - `MouseMode = tea.MouseModeCellMotion`
  - `KeyboardEnhancements.ReportEventTypes = true` asks for key releases
  - `Cursor = tea.NewCursor(x, y)`, then set `Shape` (`CursorBlock`, `CursorUnderline`, `CursorBar`) and `Blink`. `nil` hides it.
- Key presses are `tea.KeyPressMsg`. `tea.KeyMsg` is an interface that also matches releases, so matching it counts keys twice.
- Typed characters are in `msg.Key().Text`. Space is the string `"space"` in `msg.String()`.
- `Key.IsRepeat` and `tea.KeyReleaseMsg` only arrive with the kitty keyboard protocol or the Windows console API. Never depend on them.
- WezTerm on its own (20240203, Windows) sends **neither releases nor repeats**: a held key is a row of ordinary presses, about 33 ms apart after 500 ms. Checked on 2026-12-29 by sending key messages to a WezTerm window.
- Bubble Tea only hears about a new size on Windows from a console event, and drawing follows that number. `tea.WindowSizeMsg` sent with `Program.Send` also resizes the drawing.
- Inside Herdr 0.9.5 (in WezTerm, Windows): releases arrive for ordinary keys. `IsRepeat` was never set, even for held keys. Releases never came for Enter, Backspace and Ctrl+Backspace, but always came for letters. A held key repeats after about 510 ms, then every 32 ms. `ctrl+backspace` arrives correctly.
- Mouse messages are `MouseClickMsg`, `MouseReleaseMsg`, `MouseWheelMsg` and `MouseMotionMsg`. Positions start at 0.
- Paste arrives as `tea.PasteMsg`, focus as `tea.FocusMsg` and `tea.BlurMsg`.
- `tea.Tick` fires once. Return it again to repeat.
- When stdin is not a terminal, Bubble Tea opens the terminal itself for keys. **On Windows this hangs on quit**, because its cancellable reader is only used when the console is `os.Stdin`. Make the console stdin first (`CONTRACT.md`, section 13). Read the pipe fully before that.
- Bubble Tea catches panics and restores the terminal. Do not use `WithoutCatchPanics`.
- Use `tea.Sequence`. `tea.Sequentially` is gone.

## Lip Gloss v2

- `lipgloss.Color("6")` is a function that returns a `color.Color`. For the 16 terminal colours use the constants: `lipgloss.Cyan`, `lipgloss.BrightBlack`, `lipgloss.Red`.
- Measure with `lipgloss.Width`, which ignores escape codes and handles wide characters.
- To put the palette on top of a screen, use `lipgloss.NewLayer` and `lipgloss.NewCompositor`.
- **Deprecated, do not use:** `Style.Copy` (just assign), `ColorWhitespace`, `GetBorderTopWidth`, `UnsetBorderTopBackgroundColor`.

## Bubbles v2

- `textinput.New()`, then `SetWidth`, `SetValue`, `CharLimit`.
- Call `SetVirtualCursor(false)` and use `Cursor()` to get the real terminal cursor. Move it by the box's position.
- Match keys with `key.Matches(msg, binding)`.

## huh v2

- `Form.Update` returns `(huh.Model, tea.Cmd)`. Convert the result back to `*huh.Form` before storing it.
- `Form.View()` returns a string.
- Colours: `form.WithTheme(huh.ThemeFunc(huh.ThemeBase16))`. It uses the terminal's 16 colours.
- When it is inside our app, handle Esc and Ctrl+C before passing keys to the form.
- Give each field a `Key` equal to the option ID, and read it with `GetString`.
- **Deprecated, do not use:** `Input.Password`.
- huh was built against older Bubble Tea and Bubbles releases (v2.0.8 and v2.1.1). Go will use our newer ones. If the settings page behaves oddly, check this first.

## log v2

- `log.NewWithOptions(w, log.Options{ReportTimestamp: true, Level: log.ErrorLevel})`.
- Never log to stdout or stderr while the app is on screen. It would break the picture.

## Oto v3

- No C compiler is needed on Windows, macOS or Linux.
- Only one context may exist in a program. `NewContext` returns a channel that closes when it is ready. Then check `ctx.Err()`.
- Two buffers add delay: `NewContextOptions.BufferSize` (a duration) and `Player.SetBufferSize` (bytes).
- Measured on the user's Windows machine, trigger to device, as median read wait plus queued audio: default buffers over 800 ms, 20 ms device + 20 ms player about 42 ms, 20 + 10 about 13 ms, 10 + 10 about 12 ms but the queue ran empty once. The device buffer (about 20 ms) comes on top.
- Linux uses PulseAudio, or ALSA if there is none. If neither exists, slyde must stay silent and keep working.
- **Keep a reference to the player.** Oto uses `runtime.AddCleanup`, so a player nothing refers to is closed by the garbage collector, silently.
- `Err()` being nil does not mean anything was heard. Check that the reader is still being read.
- **Deprecated, do not use:** `Player.Reset`, `Player.Close`.

## teatest v2

- It is experimental, so keep it in `_test.go` files.
- `teatest.NewTestModel(t, model, teatest.WithInitialTermSize(80, 24))`.

## From monkeytype

Pinned to commit `b03a2876651ae88743037329418e94128a29a317` (2026-12-19), GPL-3.0.

| What | Path |
|---|---|
| Word list | `frontend/static/languages/english.json` |
| nk creams clicks | `frontend/static/sounds/click4/` (6 files) |
| damage error sound | `frontend/static/sounds/error1/1.wav` |

Checked in step 2: 200 words with no duplicates, all plain ASCII, longest 8 letters. All 7 sounds are 44100 Hz 16-bit PCM; clicks are stereo, the damage sound is mono. Total 195 KB.
