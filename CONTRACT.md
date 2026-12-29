# slyde contract

This is the source of truth for every worker. Names, types, numbers and edge cases here are exact.
If something is wrong or missing, stop and tell the lead. Do not invent a different API.
Screen layouts and colours are in `docs/UI.md`. Library rules are in `docs/LIBRARIES.md`.

Module: `github.com/SAUNAK-RAMIYA-SEBASAN/slyde`. Go: 1.27.5.

## 1. Packages

| Package | Owner | May import (from this module) |
|---|---|---|
| `internal/options` | lead | nothing |
| `internal/engine` | core | nothing |
| `internal/words` | core | nothing |
| `internal/source` | core | nothing |
| `internal/sound` | system | nothing |
| `internal/store` | system | `options` |
| `internal/errlog` | system | nothing |
| `internal/notmux` | lead | nothing; it hides `TMUX` before lipgloss loads, see the package comment |
| `internal/ui` | lead | nothing |
| `internal/ui/theme` | lead | `options` |
| `internal/ui/typing` | typing | `options`, `engine`, `ui`, `ui/theme` |
| `internal/ui/screens` | screens | `options`, `engine`, `ui`, `ui/theme` |
| `internal/app`, `main.go` | lead | everything |

Only the owner edits a package. `go.mod` and `go.sum` belong to the lead, who adds every dependency before workers start.
The lead also writes `options`, `ui` and `ui/theme` before workers start, so the interface workers compile against real code.

## 2. Rules for all packages

- No network code. No `os/exec`. No `unsafe` or cgo in our code.
- Time is always passed in as `now time.Time`. Only `app` calls `time.Now()`.
- Library packages never print, never call `os.Exit`, and never panic on bad input. They return errors.
- `app` calls engine, typing and screens from the Bubble Tea update loop only, so they need no locks. `sound`, `store` and `errlog` must be safe for concurrent use.
- Error text shown to people is lower case, says what is wrong and what to do.

## 3. options

```go
// package options
type Options struct {
	Mode        string `json:"mode"`
	Time        int    `json:"time"`
	Words       int    `json:"words"`
	Punctuation bool   `json:"punctuation"`
	Numbers     bool   `json:"numbers"`

	StopOnError string `json:"stop_on_error"`
	Blind       bool   `json:"blind"`
	RestartKey  string `json:"restart_key"`

	LineMode     string `json:"line_mode"`
	Lines        int    `json:"lines"`
	MaxWidth     int    `json:"max_width"`
	Highlight    string `json:"highlight"`
	TypedEffect  string `json:"typed_effect"`
	Caret        string `json:"caret"`
	CaretBlink   bool   `json:"caret_blink"`
	Counter      string `json:"counter"`
	LiveWPM      bool   `json:"live_wpm"`
	LiveAcc      bool   `json:"live_acc"`
	Bar          string `json:"bar"`
	Hints        string `json:"hints"`
	TypoDisplay  string `json:"typo_display"`
	HideExtra    bool   `json:"hide_extra"`
	Colour       string `json:"colour"`
	Colourful    bool   `json:"colourful"`
	FlipColours  bool   `json:"flip_colours"`
	FocusWarning bool   `json:"focus_warning"`

	Keymap       string `json:"keymap"`
	KeymapStyle  string `json:"keymap_style"`
	KeymapLegend string `json:"keymap_legend"`
	KeymapLayout string `json:"keymap_layout"`

	SoundClick bool   `json:"sound_click"`
	SoundError bool   `json:"sound_error"`
	Volume     int    `json:"volume"`
	Icons      string `json:"icons"`
}

type Kind int

const (
	KindChoice Kind = iota // one of Choices
	KindToggle             // "on" or "off"
	KindInt                // whole number, Min to Max
)

type Choice struct{ Value, Title string }

// Spec describes one option. The palette and the settings page are both built from Specs().
type Spec struct {
	ID       string // same as the JSON key
	Group    string // "test", "behaviour", "layout", "display", "keymap", "sound"
	Title    string
	Help     string
	Kind     Kind
	Choices  []Choice // KindChoice; for KindInt these are presets
	Min, Max int      // KindInt only
}

func Default() Options
func Specs() []Spec
func Find(id string) (Spec, bool)
func (o Options) Get(id string) string
func (o *Options) Set(id, value string) error // on error o is unchanged
func (o Options) Normalized() (fixed Options, badIDs []string)
func SingleLineLook(o Options) Options
func DefaultLook(o Options) Options
```

| ID | Values | Default |
|---|---|---|
| `mode` | `time`, `words` | `time` |
| `time` | 10 to 3600, presets 15 30 60 120 | 30 |
| `words` | 10 to 5000, presets 10 25 50 100 | 50 |
| `punctuation`, `numbers` | toggle | off |
| `stop_on_error` | `off`, `letter`, `word` | `off` |
| `blind` | toggle | off |
| `restart_key` | `enter`, `tab`, `ctrl+r` | `enter` |
| `line_mode` | `wrap`, `tape_letter`, `tape_word` | `wrap` |
| `lines` | 0 to 5, where 0 means all | 3 |
| `max_width` | 20 to 200 | 80 |
| `highlight` | `off`, `letter`, `word`, `next_word`, `next_two`, `next_three` | `letter` |
| `typed_effect` | `keep`, `hide`, `fade`, `dots` | `keep` |
| `caret` | `bar`, `block`, `underline`, `off` | `bar` |
| `caret_blink` | toggle | on |
| `counter` | `off`, `number`, `bar` | `number` |
| `live_wpm`, `live_acc` | toggle | off |
| `bar`, `hints` | `always`, `hide` (while typing), `off` | `hide` |
| `typo_display` | `off`, `below`, `replace` | `off` |
| `colour` | `cyan`, `blue`, `magenta`, `green`, `yellow` | `cyan` |
| `hide_extra`, `colourful`, `flip_colours` | toggle | off |
| `focus_warning` | toggle | on |
| `keymap` | `off`, `static`, `react`, `next` | `react` |
| `keymap_style` | `staggered`, `matrix` | `staggered` |
| `keymap_legend` | `lower`, `upper`, `blank` | `lower` |
| `keymap_layout` | `qwerty`, `dvorak`, `colemak` | `qwerty` |
| `sound_click`, `sound_error` | toggle | on |
| `volume` | 0 to 100 | 50 |
| `icons` | `unicode`, `nerd` | `unicode` |

- `Set` for integers accepts only ASCII digits, at most 5 of them, inside the range. No sign, space, decimal point or exponent. Leading zeros are fine.
- `Set` for toggles accepts only `on` and `off`.
- `SingleLineLook` sets `line_mode=tape_letter` and `highlight=word`, and touches nothing else. `DefaultLook` puts those two back to their defaults.
- `Normalized` replaces each invalid value with its default and lists the IDs it replaced.

## 4. engine

Pure typing rules and scoring. No terminal code.

```go
// package engine
import "time"

type Mode int

const (
	ModeTime Mode = iota
	ModeWords
	ModeText // the user's own file or piped text
)

type StopOnError int

const (
	StopOff StopOnError = iota
	StopLetter
	StopWord
)

type Config struct {
	Mode  Mode
	Limit int // seconds in ModeTime, words in ModeWords, ignored in ModeText
	Stop  StopOnError
}

// WordSource returns ok=false when it has no more words.
type WordSource interface {
	Next() (word string, ok bool)
}

type State int

const (
	Idle State = iota
	Running
	Finished
)

type Outcome int

const (
	Ignored Outcome = iota // nothing counted, no sound
	Correct
	Wrong // counted as a mistake, whether or not it was added
	Deleted
)

type Word struct {
	Target    []rune // read only
	Typed     []rune // read only
	Committed bool
	Blocked   bool // the last key was wrong and stop on error refused it
}

type Live struct {
	Elapsed   time.Duration
	Remaining time.Duration // ModeTime only
	Done      int           // committed words
	Total     int           // 0 in ModeTime
	WPM       float64
	Accuracy  float64
}

type Sample struct {
	At     float64 // seconds since start
	WPM    float64 // average so far
	Raw    float64 // speed in this second alone
	Errors int     // mistakes in this second
}

type Validity int

const (
	Valid Validity = iota
	TooShort
	AFK
	LowAccuracy
)

type Result struct {
	Config      Config
	Duration    time.Duration
	WPM         float64
	Raw         float64
	Accuracy    float64 // 0 to 100
	Consistency float64 // 0 to 100
	Correct     int
	Incorrect   int
	Extra       int
	Missed      int
	Samples     []Sample
	Validity    Validity
}

type Engine struct{}

func New(cfg Config, src WordSource) (*Engine, error)
func (e *Engine) Insert(r rune, now time.Time) Outcome
func (e *Engine) Backspace(now time.Time) Outcome
func (e *Engine) DeleteWord(now time.Time) Outcome
func (e *Engine) Tick(now time.Time) State
func (e *Engine) State() State
func (e *Engine) Current() int // index of the word being typed
func (e *Engine) Len() int     // words loaded so far
func (e *Engine) Word(i int) Word
func (e *Engine) Live(now time.Time) Live
func (e *Engine) Result() Result // zero value unless Finished
```

### Loading words
- `New` returns an error if the source has no words, `Limit` is outside the option range, or an enum is unknown.
- ModeWords loads exactly `Limit` words. If the source ends early, the test uses what it got. ModeText loads everything.
- ModeTime keeps at least 100 words loaded past the current one.
- `Word(i)` out of range returns a zero `Word`.

### Insert
1. If Finished, return Ignored. In ModeTime, if `now` is at or past the deadline, finish and return Ignored.
2. A space with nothing typed in the current word is Ignored. It does not start the test.
3. The first other key starts the clock at its `now`.
4. **Letter:** it is correct if it equals the target rune at that position. Extra letters are wrong.
   - `StopLetter` and wrong: not added, `Blocked=true`, return Wrong.
   - Otherwise it is added. At most 20 extra letters per word; more are Ignored.
   - Any accepted key clears `Blocked`.
5. **Space:** correct if the typed word equals the target.
   - Wrong with `StopLetter` or `StopWord`: the word is not committed, `Blocked=true`, return Wrong.
   - Otherwise the word is committed and the next one begins.
6. ModeWords and ModeText finish when the last word is typed exactly, with no space needed, or when it is committed with a space.

### Deleting
- `Backspace` removes the last typed rune. With nothing typed, it reopens the previous word only if that word is wrong. Otherwise Ignored.
- `DeleteWord` clears the current word. With nothing typed, it reopens and clears the previous word only if that word is wrong.
- Deleting clears `Blocked`, never starts the clock, and never changes accuracy.

### Finishing
- ModeTime: `Duration` is exactly `Limit` seconds, however late the tick arrives.
- Other modes: from the first key to the last key. They also stop at `MaxDuration` = 3 hours, so memory is bounded.
- If `now` goes backwards, treat it as the latest time already seen.

### Scoring
`minutes = Duration in minutes`. Every division by zero gives 0. No result may be NaN or infinite.
- **WPM:** `chars / 5 / minutes`. `chars` is the letters of exactly right words, plus one for each space that committed a right word. The word being typed counts its letters if they are all right so far, in every mode, so live speed moves smoothly.
- **Raw:** the same formula over all letters still on screen, plus one for each committed word.
- **Accuracy:** right keys / (right keys + wrong keys) x 100. Fixing a mistake does not undo it.
- **Correct:** letters matching their target position in any word, plus spaces after right words. **Incorrect:** letters that do not match. **Extra:** letters past the end. **Missed:** target letters not typed in committed words.
- **Samples:** one per full second. A last part of 0.5 s or more gets its own sample, with raw scaled to its length. A shorter part is dropped, but its errors go to the sample before it. A test under 1 s has one sample.
- Before handling any event, fill in samples for every second that has passed.
- **Consistency:** `100 * (1 - tanh(c + c^3/3 + c^5/5))`, where `c` is the population standard deviation of the raw samples divided by their mean. Mean 0 gives 0. Check values: c=0 gives 100, c=0.1 gives 90.00, c=0.5 gives 50.10.
- **Validity**, first match wins: Duration under 2 s is TooShort; more than half of the samples with no key at all is AFK; accuracy under 50 is LowAccuracy.

Consistency and the word rules follow monkeytype at commit `b03a287`. The validity limits are our own.

### Required tests
- A table for every rule above, plus all three stop modes.
- 10 five-letter words typed perfectly in 6 s: 59 chars, WPM 118, accuracy 100.
- Fuzz test: any sequence of runes, deletes and times never panics, and all results are finite and in range.

## 5. words

```go
// package words
type Config struct {
	Punctuation bool
	Numbers     bool
	Total       int // 0 when unlimited
}

type Generator struct{}

func New(cfg Config, seed uint64) *Generator
func (g *Generator) Next() (string, bool) // false only after Total words, if Total > 0
```

- The list is monkeytype's `frontend/static/languages/english.json` at commit `b03a287`, embedded as one word per line in `internal/words/english.txt`.
- The list has `I` with a capital. Without punctuation it comes out as `i`, because capitals belong to punctuation. With punctuation it stays `I` everywhere in a sentence.
- Uses `math/rand/v2` with PCG. The same seed gives the same words.
- A base word is never the same as either of the previous two.
- **Numbers:** each word has a 10% chance to become 1 to 4 digits, with no leading zero.
- **Punctuation:** capitalise the first word and any word after `.`, `?` or `!`. The last word ends the sentence when `Total` is set. Otherwise a word has a 10% chance to end a sentence: 80% `.`, 10% `?`, 10% `!`. If it did not, it has a 10% chance of one of: `,` (50%), `"word"` (15%), `(word)` (15%), `word;` (10%), `word:` (10%). Never two marks in a row on neighbouring words.

## 6. source

```go
// package source
import (
	"errors"
	"io"
)

const (
	MaxBytes     = 1 << 20
	MaxWords     = 5000
	MaxWordRunes = 64
)

var (
	ErrNotRegular  = errors.New("not a regular file")
	ErrTooLarge    = errors.New("text is larger than 1 MiB")
	ErrNotUTF8     = errors.New("not UTF-8 text")
	ErrEmpty       = errors.New("no words to type")
	ErrUnsupported = errors.New("this script needs combined characters, which slyde can't handle yet")
)

type Text struct {
	Name      string // cleaned base name, at most 40 runes; "stdin" for a pipe
	Words     []string
	Truncated bool // only the first MaxWords words were kept
}

func FromFile(path string) (Text, error)
func FromReader(r io.Reader, name string) (Text, error)
func NewWords(t Text) *List

type List struct{}

func (l *List) Next() (string, bool)
```

- Check with `os.Stat` before opening, so a pipe or device cannot block us. Check again on the open handle.
- Read through a limit of `MaxBytes+1`. Never trust the reported size.
- Clean in this order:
  1. If the text starts with a UTF-16 byte order mark (either byte order), convert it to UTF-8. Windows PowerShell writes such files. Broken UTF-16 gives `ErrNotUTF8`. The converted text must also fit in `MaxBytes`. Otherwise remove a UTF-8 byte order mark.
  2. Reject NUL bytes and invalid UTF-8 with `ErrNotUTF8`.
  3. Remove whole ANSI sequences with `ansi.Strip`.
  4. Normalise to NFC with `golang.org/x/text/unicode/norm`.
  5. Turn curly quotes, dashes, ellipsis and special spaces into what a keyboard types: `'`, `"`, `-`, `...`, space.
  6. Drop emoji and other picture symbols, which nobody can type: Unicode So, skin tones U+1F3FB to U+1F3FF, variation selectors U+FE00 to U+FE0F, and the keycap mark U+20E3.
  7. Treat tab, newline and carriage return as spaces, then drop all other Unicode Cc and Cf characters.
  8. If any combining mark (Unicode M) is left, return `ErrUnsupported`.
- `Name` goes through the same cleaning, because a file name can contain escape codes too.
- Split on spaces. Words over `MaxWordRunes` are cut into pieces of that size.
- Fuzz test: any bytes never panic, and no output contains a control character.

## 7. sound

```go
// package sound
type Player struct{}

// New never fails. The device opens in the background, and only if a sound is on.
func New(click, errorSound bool, volume int) *Player
func (p *Player) Click()
func (p *Player) Error()
func (p *Player) Set(click, errorSound bool, volume int)
func (p *Player) Err() error // why sound is unavailable, or nil
func (p *Player) Close()
```

- `Click` and `Error` return at once and never block typing. Until the device is ready they do nothing. All methods are safe on a nil `*Player`.
- Assets: monkeytype's `sounds/click4` (nk creams, 6 files) and `sounds/error1` (damage, 1 file), pinned to commit `b03a287` and embedded.
- Click picks a random file, never the same one twice in a row.
- Decode the WAV files once with a small parser that checks every length and skips unknown chunks (each file has a `LIST` chunk before `data`).
- Every file is 44100 Hz, 16-bit PCM. The clicks are stereo and `error1` is mono, so copy its one channel to both sides. No resampling is needed; reject any other format with an error.
- Clicks 2 to 6 start with 4 to 8 ms of near silence. When decoding, cut everything before the first sample above 2% of that file's peak, keeping 1 ms before it.
- One Oto context and one Oto player for the whole program. The player reads from our own mixer, which has 16 voices. A 17th sound replaces the oldest. Clip the sum; do not let it wrap.
- **Oto's player keeps its own buffer on top of the device buffer.** Set both, or clicks will be late: with the defaults, 750 ms of audio was queued. Use `BufferSize: 20 * time.Millisecond` and `SetBufferSize(1764)`, which is 10 ms.
- Opening the device took 0.7 to 1.3 s on the user's machine, so it must happen in the background.
- **Keep the Oto context and player in fields of `Player` for its whole life.** If nothing refers to the Oto player, Go cleans it up and sound stops with no error. This really happened in step 2.
- A test calls `runtime.GC()` a few times and checks that the mixer is still being read. It is skipped when there is no audio device.
- Only a sound server on this computer is used. Servers in `PULSE_SERVER` that are not socket files are dropped before the device opens.
- The device rests after 30 s without a sound, because an open one uses about 4% of a core even when silent. The next sound wakes it.
- Volume is 0 to 100 and is applied in the mixer. 50, the default, plays the files at their own level, which the user heard and liked. 100 is twice that: `gain = volume / 50`. The files peak at 32% of full scale, so one sound at 100 does not clip.

## 8. store

```go
// package store
import (
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

type Best struct {
	WPM         float64   `json:"wpm"`
	Raw         float64   `json:"raw"`
	Accuracy    float64   `json:"accuracy"`
	Consistency float64   `json:"consistency"`
	At          time.Time `json:"at"`
	MaxAccuracy float64   `json:"max_accuracy"`
}

type Store struct{}

// Open always returns a usable store. With an error, it works in memory only.
func Open(dir string) (*Store, error)
func ConfigDir() (string, error)
func StateDir() (string, error)
func Key(mode string, limit int, punctuation, numbers bool) string
func (s *Store) LoadOptions() (options.Options, error) // always usable, even with an error
func (s *Store) SaveOptions(o options.Options) error
func (s *Store) Best(key string) (Best, bool)
func (s *Store) Submit(key string, b Best) (isBest bool, previous Best, err error)

// Entry is a saved best with its key taken apart again.
type Entry struct {
	Mode                 string // "time" or "words"
	Limit                int
	Punctuation, Numbers bool
	Best
}

func (s *Store) Bests() []Entry
```

- `ConfigDir` is `os.UserConfigDir()/slyde` and holds `settings.json` and `bests.json`. `StateDir` is `os.UserCacheDir()/slyde` and holds the log. If `SLYDE_HOME` is set, both use it, which makes a portable install and safe tests.
- `Key` looks like `time-30`, `words-50-p`, `words-50-n`, `time-60-p-n`.
- A best is the highest WPM; on a tie, the higher accuracy. `MaxAccuracy` is tracked on its own.
- `app` never submits invalid tests or the user's own text.
- JSON files have `"version": 1`. Unknown fields are ignored. Files over 64 KiB are treated as damaged.
- `LoadOptions` errors: `store.ErrBadValues` (check with `errors.Is`) means the file was fine but some values were not allowed. Only then does the app save the repaired settings at launch, so the message does not come back.
- If `settings.json` is there but can't be read (locked, no permission), try again like for `bests.json`. If it still fails, use the defaults for this run and **never write the file in this run**: `SaveOptions` keeps the settings in memory and returns an error that says why. Otherwise the defaults would replace the user's good settings. The same goes for a damaged `settings.json` that can't be renamed to `.bad`: it is the user's only copy. And for `bests.json`: if a damaged one can't be renamed, `Submit` keeps the best in memory, returns an error, and tries again with the next one.
- **Settings changed while slyde runs** (by hand or by another copy): `SaveOptions` rereads the file and writes only the options that differ from what this copy last loaded or saved; every other option keeps the value in the file. If the file became damaged, rename it to `.bad` first and write all options. If it can't be read or renamed, leave it alone, return an error, and try again at the next save. Options taken from the file do not change the running copy.
- If `bests.json` has entries that make no sense, copy the file to `bests.json.bad` before it is next written.
- A damaged file is renamed to `<name>.bad`, replacing an older one, and defaults are used.
- Save by writing a temp file in the same folder, syncing, closing, then renaming. Retry the rename 3 times, 20 ms apart, because Windows virus scanners can hold the file.
- If a JSON file is a symbolic link, write to the file it points to and keep the link.
- `Open` removes temporary files that a killed slyde left behind, next to each JSON file (or next to the file its link leads to). Only ordinary files, not links, whose name is exactly that file's name, a dot, digits and `.tmp`, and that are over one hour old, so a save by another copy is never touched. If removing fails, say nothing and try again next time.
- Reread `bests.json` before each `Submit`, so two running copies do not erase each other. Keep at most 500 keys, dropping the oldest.
- `Bests` lists every best: time before words, then by limit, then plain, punctuation, numbers, both. Keys that `Key` could never have made (or with a limit outside the range of the option) are left out of the list but stay in the file. Like `Best`, it never waits for the disk.
- **Two copies saving at the same moment:** reading, changing and writing a JSON file happens while holding a lock that the operating system gives (`LockFileEx` on Windows, `flock` elsewhere, both from `golang.org/x/sys`) on the file `slyde.lock` in the settings folder. The system frees it when a program ends, even in a crash, so it can never stay stuck. Try for at most 500 ms. If the lock can't be had (another copy hangs, or the disk does not support locks), save anyway: losing the lock must never lose a save. The lock file stays there, is empty, and is never deleted, since deleting it would let two copies hold different locks. No lock when working in memory only.
- Folders are 0700 and files 0600.
- Reject NaN, infinite and negative numbers when loading and saving.

## 9. errlog

```go
// package errlog
type Log struct{}

func Open(dir string) *Log // never nil; if the file can't be opened, it discards
func (l *Log) Error(op string, err error, keyvals ...any)
func (l *Log) Panic(value any, stack []byte)
func (l *Log) Path() string
func (l *Log) Close() error
```

- Built on `charm.land/log/v2`, with time and plain text output. The file is `slyde.log`.
- At 512 KiB it is renamed to `slyde.log.1`, replacing the old one, so it never uses more than 1 MiB.
- The same `op` and error text within 60 s is written once. The next entry after that says how many were skipped.
- Never log typed keys, words or file contents.

## 10. ui and theme

```go
// package ui
import tea "charm.land/bubbletea/v2"

type Zone struct {
	X, Y, W, H int
	Action     Action
}

// Frame is one finished picture. Content is exactly the size asked for.
type Frame struct {
	Content string
	Cursor  *tea.Cursor // nil hides it
	Zones   []Zone
}

type ActionKind int

const (
	None    ActionKind = iota
	Close              // leave this screen
	Set                // change option ID to Value
	Restart            // new words
	Repeat             // same words again
	Open               // open screen ID: "palette", "settings", "help", "bests"; for "palette", Value may name the option to open it at
	Look               // ID: "single" or "default"
	Quit
)

type Action struct {
	Kind      ActionKind
	ID, Value string
}

func Hit(zones []Zone, x, y int) (Action, bool) // the last matching zone wins
```

```go
// package theme
import "charm.land/lipgloss/v2"

type Theme struct {
	Text, Sub, Main, Accent, Error, ErrorExtra lipgloss.Style
	Good, Cool, Special                        lipgloss.Style // right and best, raw speed, consistency
	Key, KeyDown, KeyNext, KeyWrong            lipgloss.Style
	Dots                                       []Dot // empty without colour
	Icons                                      Icons
	Colour                                     bool // false when the terminal has no colour
}

type Icons struct {
	Logo, Time, Words, Punctuation, Numbers, Custom string
	Language, Stop, Settings, Help, Next, Repeat    string
	Bests, Dot                                      string
}

// Dot is one of the terminal's colours. Name is empty for red, or a value of the "colour" option.
type Dot struct {
	Name  string
	Style lipgloss.Style
}

func New(icons, mainColour string, colour bool) Theme
func (t Theme) DotFor(name string) string // drawn, or "" without colour or for an unknown name
```

Only `theme` picks colours. Other packages use its styles and never name a colour.

## 11. typing

```go
// package typing
import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

type Model struct{}

func New(o options.Options, t theme.Theme) *Model
func (m *Model) SetOptions(o options.Options)
func (m *Model) SetTheme(t theme.Theme)
func (m *Model) SetSize(width, height int)
func (m *Model) SetFocused(focused bool)
func (m *Model) SetTextName(name string) // "" unless typing the user's own text
func (m *Model) Reset()
func (m *Model) Press(k tea.Key, outcome engine.Outcome, now time.Time)
func (m *Model) Release(k tea.Key)
func (m *Model) NextFade(now time.Time) (time.Duration, bool) // when a lit key goes out
func (m *Model) Frame(e *engine.Engine, now time.Time) ui.Frame
```

- `Frame` draws the whole typing screen: header, mode bar, status line, counter, words, keymap and hints. It must not change what a second call returns.
- **Wrapping:** never split a word, unless it is wider than the line. Extra typed letters count towards the width. A line already typed never re-wraps. The current line stays on row 2 once past the first line (row 1 when `lines` is 1).
- `lines=0` shows all lines in ModeWords and ModeText, up to what fits. In ModeTime it means 3.
- **Tape:** `tape_letter` keeps the caret in the middle column and moves the text. `tape_word` keeps the start of the current word there. A word is shown whole or not at all: a word that does not fit completely on its side is left out. The outermost shown word on each side is dimmed, all of it, but only if there are more words past it that are not shown: the first and the last word of a test are never dimmed. The word being typed is never dimmed or left out. Only a word being typed that is too long for its side is cut at the window's edge.
- **Centring:** with wrapped lines, the block of words is centred by its longest line, not by the room it could use, so the empty space on both sides differs by one cell at most. To keep the text from jumping sideways while typing, the position is worked out from the lines that are visible when the test starts, and kept until the next `Reset`, a new width or a change of options. A new height alone does not move it. Later lines may be longer, so the block then moves left only as far as needed to keep `max_width` inside the window. The counter and the "below" row line up with the words. Everything else (mode bar, status line, keymap, hints, bar counter) is centred in the window by the same rule at every size.
- **Header:** `slyde` on the left; `bests`, `settings` and `help` on the right, in that order, each with its icon. The `? help` text stays as it is. When it does not fit, drop `bests` first, then the icons.
- **Colours:** typed letters `Text`, or `Main` in colourful mode. Header icons: logo and name `Main`, bests `Accent`, settings `Cool`, help `Special`; the words beside them `Sub`. Live WPM `Main`, live accuracy `Good`. A key typed right lights in `KeyDown`, a wrong one in `KeyWrong`, and `keymap=next` uses `KeyNext`.
- **Colour dots:** before a test starts, `theme.Dots` are drawn as one row of six dots with a space between them, centred, on the last row but one (the last row is for messages). They are only to look at: no zone, no label. They hide while Running and nothing else moves. They show only if that row and the one above it are otherwise empty and no other part was dropped for lack of room, so they are the first thing to go in a small window. None without colour.
- **Widths:** measure cells with `lipgloss.Width`, never `len`.
- **Highlight:** `letter` colours typed letters as they are typed. `word` colours the whole current word. `next_*` adds the following one, two or three words. `off` shows only errors.
- With a word highlight, a `Blocked` word is drawn fully in the error style, as monkeytype does. With `letter`, only the next letter is.
- **Blind** hides every error cue on this screen, but the results still show them.
- `typo_display=below` puts the wrong letter under the right one and gives every line a second row. `replace` shows it in place.
- **Caret** is the real terminal cursor, through `Frame.Cursor`. Never draw a fake one. Hide it when unfocused.
- **Unfocused** with `focus_warning` on: dim the words and show "press any key to focus". The clock keeps running. The app takes a key press or a left click as focus too, because some terminals miss a report.
- **Keymap react:** a key lights in the same frame as its press and goes out after 120 ms. Once any `Release` has been seen in this run, a key instead stays lit until its own release, but never longer than 1 s after its last press, because releases can get lost. A wrong key uses `KeyWrong`, unless Blind is on. Shifted characters light their base key. Unknown keys light nothing.
- **Keymap next:** the next needed key is lit.
- Clicking `custom` in the mode bar gives `Open`, ID `palette`, with the current mode (`time` or `words`) as its Value.
- Blind mode also hides live WPM, because it drops on a mistake. Live WPM is not shown in the first second, when it means nothing.
- With `lines=0`, extra letters may add lines: the top row stays still and the block grows downwards while there is room.
- If a key is refused by stop on error and the word has no next letter, its last letter gets the error mark. Not in blind mode.
- `bar=hide` and `hints=hide` hide while Running. The space stays reserved, so nothing jumps.

Keymap rows, left to right, then a space bar:

| Layout | Row 1 | Row 2 | Row 3 |
|---|---|---|---|
| `qwerty` | `qwertyuiop[]` | `asdfghjkl;'` | `zxcvbnm,./` |
| `dvorak` | `',.pyfgcrl/=` | `aoeuidhtns-` | `;qjkxbmwvz` |
| `colemak` | `qwfpgjluy;[]` | `arstdhneio'` | `zxcvbkm,./` |

## 12. screens

```go
// package screens
import (
	tea "charm.land/bubbletea/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

type Screen interface {
	Init() tea.Cmd
	Update(msg tea.Msg) ([]ui.Action, tea.Cmd)
	SetTheme(t theme.Theme)
	SetSize(width, height int)
	Frame() ui.Frame
}

type ResultData struct {
	Result   engine.Result
	Options  options.Options
	TextName string  // set for the user's own text
	BestWPM  float64 // 0 when there is none
	IsBest   bool
}

func NewResults(d ResultData, t theme.Theme) Screen
func NewPalette(o options.Options, t theme.Theme) Screen // Frame is just the box; app centres it
func NewPaletteAt(o options.Options, optionID string, t theme.Theme) Screen // starts at that option's list or number box
func NewSettings(o options.Options, t theme.Theme) Screen
func NewHelp(o options.Options, version string, t theme.Theme) Screen

// BestRow is one line of the personal bests page.
type BestRow struct {
	Mode                              string // "time" or "words"
	Limit                             int
	Punctuation, Numbers              bool
	WPM, Raw, Accuracy, Consistency   float64
	At                                time.Time
}

func NewBests(rows []BestRow, t theme.Theme) Screen // rows are already in order
```

- **Results:** WPM and raw are rounded. Accuracy and consistency are rounded down, so 99.9 never shows as 100. An invalid test says why, for example `invalid: accuracy under 50%`, and never shows as a best.
- **Results layout:** graph and details share one block, centred in the window. The details (test type, raw, characters, consistency, time) are spread over the full width of the block with equal gaps, give or take one cell: the first starts at its left edge and the last ends at its right edge. Buttons and the best line are centred. If they do not fit, keep today's narrow layouts, centred.
- **Results colours:** WPM number and line `Main`, accuracy `Good`, raw number and line `Cool`, consistency `Special`, time `Accent`, characters `Text` with the wrong, extra and missed counts in `Error` when above 0. A new best is `Good`, with ", was 97" in `Sub`. Labels stay `Sub`. Where both lines share a cell, the dots of both are drawn in the WPM colour.
- **Bests page:** a title, then one row per best under column names: test (`time 30`, `words 50`, with `punctuation` and `numbers` added), wpm, raw, accuracy, consistency, date (`2026-12-29`, local time). Whole block centred. An empty line between time and words. Same rounding and colours as the results. Up/down or ctrl+p/ctrl+n, pgup/pgdown, home/end and the mouse wheel scroll when it does not fit, and it shows that there is more. Narrow windows drop raw, then consistency, then date, and shorten `punctuation` and `numbers` to their icons. Never cut a value. A best without a date shows `-`. A `[]BestRow` message replaces the rows and keeps the scroll position. With no bests: `no personal bests yet` and `finish a test to set one`. Esc closes it.
- **Centring:** every page is centred by the width of what it really draws, at every size; left and right empty space differ by one cell at most. The palette box is centred by the app.
- **Graph:** WPM and raw lines in braille dots, error marks, a labelled scale from 0 to a round number above the maximum, and seconds along the bottom. When there are more samples than columns, average each group for the lines and add up its errors. It is dropped when under 30 columns or 6 rows.
- **Palette:** built from `options.Specs()`, plus restart, both looks, personal bests, settings, help and quit. Type to filter: every typed word must appear in the title, group or choice, ignoring case. Up/down or ctrl+p/ctrl+n move, Enter picks, Esc goes back one level and then closes. A choice opens a second list with the current value marked. A number opens an input that shows its range. Bad input shows the reason and stays open.
- **Settings keys:** Up on the first row goes to the row of group names (test, behaviour, ...). There Left and Right change the group and the chosen name is clearly marked; Down or Enter goes back to the first row; Up does nothing. Down on the last row does nothing: the list no longer goes round. Tab and Shift+Tab still change the group from anywhere, and keep the group row chosen if it was. The hint line says what works where you are.
- **Settings:** huh, one group per page, built from the same specs. Choices and toggles return a `Set` action at once; there is no save button. Numbers use an input checked with `options.Set`, and return `Set` only on Enter or when the field is left, never while typing. Esc closes and drops a number that was not finished.
- **Help:** at the top, centred: `slyde` in `Main` with the version in `Sub` beside it (`dev` for a build that is not a release; `--version` shows it in full), then `a minimal, offline typing test for your terminal`, then `free software · gpl-3.0`. Below it keys, commands, file use, where settings and the log are kept, and last the credits, which name only the work of others. Everything scrolls together. Narrow windows wrap or shorten the title lines, never cut them.
- **Main colour:** beside each choice of the `colour` option, in the palette list and in settings, stands its dot (`DotFor`) and a space. It does not change what typing in the palette finds.
- `NewPaletteAt` with an unknown ID, or a toggle, behaves like `NewPalette`. For a number it starts in the input box, ready to type. Esc there closes the palette, because there is no list behind it.
- **Clicks:** the app finds the zone with `ui.Hit`, then passes its `ui.Action` to the screen's `Update` as a message and carries out what comes back. Zones of kind `None` are for the screen itself.
- Every message the app does not use itself goes to the open screen's `Update`.
- `Submit` can answer that another copy of slyde had already saved a better best. The app then sends `screens.BestChecked{IsBest bool; BestWPM float64}` to the results page, which changes only that text. The chosen button stays chosen.
- After any option changes, the app sends the new `options.Options` as a message to every open page. The results page uses it for the restart key and its hint; its "test type" keeps describing the finished test. Other pages may ignore it, and none may answer it with an action.
- Text from outside (names, paths, environment) is stripped of control characters before it is drawn.
- The palette returns `Close` first, then the action. Esc on the results page returns `Open` with `palette`.
- The palette input is limited to 64 characters. Pasted text has control characters removed.

## 13. app

- One root Bubble Tea model with one active screen and an optional palette on top.
- **Key order:** Ctrl+C always quits. Then the open screen or palette gets the key. On the typing screen: Esc opens the palette, then the restart key, then deleting, then letters.
- **Shortcuts**, from anywhere except the "make the window bigger" screen: `ctrl+g` help, `ctrl+s` settings, `ctrl+t` personal bests. They close the palette. The three pages replace each other instead of piling up, so Esc goes back to where you were before (typing or results). Pressing the shortcut of the open page does nothing. When a save finishes while the bests page is open, the app sends it the new rows. The help page lists them, and the palette shows each beside its entry. The header stays as it is.
- **Deleting:** `backspace` deletes a letter. `ctrl+backspace`, `alt+backspace`, `ctrl+w` and `ctrl+h` delete the word.
- **Letters:** every rune of `key.Text` goes to the engine. A held letter types once, as in monkeytype. Ignore a printable press if `IsRepeat` is set, or if all of these are true: this key has been released before in this run, the same `Key.Code` is still down, and its last press was under 1.1 s ago. An ignored repeat still updates that last-press time. Forget all held keys on focus loss. Match on `Key.Code`, because Shift may be released first. A release forgets both its `Code` and its `ShiftedCode`; if neither was down, forget all held keys, because some terminals report a shifted symbol under one code when pressed and another when released. `KeyExtended` (input methods) is never a held key. Held backspace does repeat. **By speed:** some terminals (WezTerm on Windows) report neither releases nor repeats. So a press is also a repeat when it comes 10 to 100 ms after the last press of the same key, and that key has already come again after a pause of 200 ms or more, with no other key in between. That is the rhythm of a held key on every system. This types one extra letter, because the first repeat looks just like a double letter. Letters that arrive in a burst (under 10 ms apart), such as `www` or `...` over a slow connection, are all kept. The rule always applies, since other programs in between can invent releases.
- `Repeat` gives the same words as the test just finished, also after other options were changed. Changing the test itself (mode, length, punctuation, numbers) gives other words.
- The restart key also works on the results page. For the user's own text it starts the same text again.
- Opening the palette or changing any option in the `test` or `behaviour` groups resets a running test.
- Changing `mode`, `time` or `words` while typing your own text leaves that text and starts a normal test.
- When the restart key is Enter, the results page handles it, because Enter also picks its buttons and starts on "next test".
- Messages on the last row are at most 30 characters, so they fit the narrowest window. They show one after another, never the same one twice at once, and are drawn under the palette. The key that clears "press any key to focus" also does its normal work, so nobody loses a letter.
- Pasted text is ignored on the typing screen.
- **Ticks:** only while Running, every 100 ms or at the deadline if that is sooner, plus one for a key fading out. None when idle, apart from the size check, which costs almost nothing. Each tick carries the test's number, and old ones are ignored.
- **Sound:** Correct plays the click. Wrong plays the error sound, or the click if the error sound is off. Deleted plays the click. Ignored is silent.
- **View flags:** alternate screen, focus reports, click mouse mode, and key event types so releases arrive where supported.
- **Small windows:** drop hints, then the keymap, then the mode bar, then the header. Below 30 x 6, show only "make the window bigger". No size may panic, including 0 x 0.
- **Size:** a size report can get lost, for example when a font change and a window manager resize the window at almost the same time. So the app compares the real size with the one it draws for twice a second, and when they differ it acts as if the report had come. 300 ms after the last size change it also redraws everything once. Nothing is drawn when the size is right.
- **Crashes:** Bubble Tea restores the terminal. Log the panic, print one line with the log's path, exit 1.
- **Saving** runs in one background worker, in order, not in the update loop. On quit the app waits up to 2 s for it to finish. A failed save shows a short notice and is logged. The app keeps running.

### Command line

| Command | What happens |
|---|---|
| `slyde` | start |
| `slyde file.txt` | type that file |
| `cat file.txt \| slyde` or `slyde -` | type the piped text |
| `slyde -h`, `--help` | help, exit 0 |
| `slyde -v`, `--version` | version, exit 0 |

- A file argument wins over a pipe. More than one file, or an unknown flag, prints one line of help and exits 2. An unreadable file prints why and exits 1.
- **Piped text on Windows needs a fix, proven in step 2.** Left alone, Bubble Tea 2.4.1 reads keys but hangs when quitting. After reading the pipe and before starting the program, open `CONIN$`, call `windows.SetStdHandle(windows.STD_INPUT_HANDLE, ...)` with it, and set `os.Stdin` to it. This goes in `internal/app/stdin_windows.go`, with a do-nothing version for other systems.
- If output is not a terminal, say so and exit 1.
- Help, version and errors are plain text on normal output or stderr, and never open the full-screen app.

## 14. Limits we measure

| What | Target |
|---|---|
| One key press, update plus drawing, at 200 x 50 | under 2 ms |
| Start to first picture | under 150 ms |
| Memory in use after 100 tests | under 60 MB, not growing |
| Processor use while idle | about 0% |
| Program size | under 20 MB |
| Key press to click sound | under 40 ms, to be confirmed in step 2 |

## 15. Done means

- `gofmt -l .` prints nothing, `go vet ./...` is clean, and `go test ./...` passes. `go test -race` passes for `sound`, `store` and `errlog`.
- Tests cover each rule in your section. Interface packages also have saved-picture tests at 120x40, 80x24 and 40x12, and run every option value once.
- Nothing marked deprecated is used.
- Your report lists what you built, what you tested, and anything you could not do.

## 16. Reviews

Every review follows these rules, now and for later changes.

1. **Nobody reviews their own code.** The lead's own code (`app`, `main.go`, `options`, `ui`, `ui/theme`) is reviewed by a worker.
2. **Every finding is written down** in a review file per package, with a number, how bad it is, the file and line, and the steps that show it.
   - **Must fix:** crash, hang, lost data, security problem, wrong score, or anything that breaks this contract.
   - **Should fix:** clearly worse for the user, but still works.
   - **Optional:** everything else.
3. **The owner fixes it and adds a test** that fails without the fix. If a test is not possible, the file says why.
4. **The same reviewer checks each fix again** by running it, not by reading the owner's message. Only the reviewer may mark a finding closed.
5. **Fixes can break other things,** so the reviewer also looks at what the fix changed around it.
6. **A review has passed** only when all of these are true:
   - every rule in the package's contract section has been checked, and the file lists them
   - no "must fix" or "should fix" finding is open, unless the user has agreed to leave it
   - the full checks in section 15 pass on the joined program, run by the lead
7. **Reviewers stay open** until every review has passed and the real app has passed step 5, so problems found there go back to someone who knows the code. The lead closes them only then, and tells the user.
