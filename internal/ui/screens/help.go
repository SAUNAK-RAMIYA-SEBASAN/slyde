package screens

import (
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

const helpWidth = 84

type helpSection struct {
	name string
	rows [][2]string // what to press or type, and what it does
}

type help struct {
	o                     options.Options
	t                     theme.Theme
	width, height, scroll int
	settingsPath, logPath string
}

// NewHelp explains keys, commands and files.
func NewHelp(o options.Options, t theme.Theme) Screen {
	return &help{
		o: o, t: t,
		settingsPath: filePath(os.UserConfigDir, "settings.json"),
		logPath:      filePath(os.UserCacheDir, "slyde.log"),
	}
}

// filePath follows the same rule as the store: SLYDE_HOME wins over the system's folder.
func filePath(systemDir func() (string, error), name string) string {
	if home := os.Getenv("SLYDE_HOME"); home != "" {
		return filepath.Join(home, name)
	}
	dir, err := systemDir()
	if err != nil {
		return "not saved, no folder found"
	}
	return filepath.Join(dir, "slyde", name)
}

func (h *help) Init() tea.Cmd             { return nil }
func (h *help) SetTheme(t theme.Theme)    { h.t = t }
func (h *help) SetSize(width, height int) { h.width, h.height = width, height; h.scrollBy(0) }

func (h *help) sections() []helpSection {
	return []helpSection{
		{"keys", [][2]string{
			{h.o.RestartKey, "new test"},
			{"esc", "command palette: every option and command"},
			{"ctrl+backspace", "delete a word (ctrl+w works too)"},
			{"ctrl+c", "quit"},
			{"shift + mouse", "select text, in most terminals"},
		}},
		{"commands", [][2]string{
			{"slyde", "start"},
			{"slyde file.txt", "type your own text"},
			{"cat file.txt | slyde", "type text from another command"},
			{"slyde --help", "short help"},
			{"slyde --version", "version"},
		}},
		{"your own text", [][2]string{
			{"kind", "plain utf-8 text, up to 1 MiB and 5000 words"},
			{"scores", "shown, but not kept as a personal best"},
		}},
		{"files", [][2]string{
			{"settings", h.settingsPath},
			{"error log", h.logPath},
			{"private", "slyde never goes online, and never logs what you type"},
		}},
		{"credits", [][2]string{
			{"monkeytype", "the idea, word list and sounds (gpl-3.0)"},
			{"charm", "bubble tea, lip gloss, bubbles, huh and log"},
			{"oto", "sound output"},
			{"slyde", "free software, gpl-3.0"},
		}},
	}
}

// lines lays the text out in two columns, or one under the other when the window is narrow.
func (h *help) lines() []string {
	width := h.textWidth()
	left := 23
	if width < 60 {
		left = 0
	}
	var out []string
	for i, s := range h.sections() {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, h.t.Main.Render(s.name))
		for _, r := range s.rows {
			name := h.t.Accent.Render(r[0])
			indent := left
			if left == 0 {
				out = append(out, ansi.Truncate(name, width, "…"))
				indent = 2
			}
			// Wrap also cuts long paths, which have no spaces.
			for n, text := range strings.Split(ansi.Wrap(clean(r[1]), max(1, width-indent), ""), "\n") {
				lead := strings.Repeat(" ", indent)
				if n == 0 && left > 0 {
					lead = fit(name, left)
				}
				out = append(out, lead+h.t.Text.Render(text))
			}
		}
	}
	return out
}

func (h *help) textWidth() int { return max(1, min(helpWidth, h.width-4)) }

// room is how many lines of text fit above the hint.
func (h *help) room() int { return max(1, h.height-2) }

func (h *help) scrollBy(n int) {
	h.scroll = max(0, min(h.scroll+n, len(h.lines())-h.room()))
}

func (h *help) Update(msg tea.Msg) ([]ui.Action, tea.Cmd) {
	switch msg := msg.(type) {
	case ui.Action:
		return []ui.Action{msg}, nil
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			h.scrollBy(-3)
		case tea.MouseWheelDown:
			h.scrollBy(3)
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return []ui.Action{{Kind: ui.Quit}}, nil
		case "esc", "enter", "q":
			return []ui.Action{{Kind: ui.Close}}, nil
		case "up", "k", "ctrl+p":
			h.scrollBy(-1)
		case "down", "j", "ctrl+n":
			h.scrollBy(1)
		case "pgup":
			h.scrollBy(-h.room())
		case "pgdown", "space":
			h.scrollBy(h.room())
		case "home":
			h.scrollBy(-h.scroll)
		case "end":
			h.scrollBy(len(h.lines()))
		}
	}
	return nil, nil
}

func (h *help) Frame() ui.Frame {
	if h.width <= 0 || h.height <= 0 {
		return ui.Frame{}
	}
	all := h.lines()
	var b block
	b.add(all[h.scroll:min(len(all), h.scroll+h.room())]...)
	b.add("")
	b.zones = []ui.Zone{{Y: len(b.lines), W: lipgloss.Width("esc close"), H: 1, Action: ui.Action{Kind: ui.Close}}}
	pairs := []string{"esc", "close"}
	if len(all) > h.room() {
		pairs = append(pairs, "↑↓", "scroll")
	}
	hint := hints(h.t, h.textWidth(), pairs...)
	if h.scroll+h.room() < len(all) {
		hint += h.t.Sub.Render("   more below")
	}
	b.add(hint)
	return b.frame((h.width-h.textWidth())/2, (h.height-len(b.lines))/2, h.width, h.height)
}
