// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

const (
	paletteWidth = 60
	paletteRows  = 10
	paletteLimit = 64 // characters in the text field
	rowZone      = "row"
)

// item is one line of the palette.
type item struct {
	title, value, help string
	search             string        // everything typing can match, lower case
	action             ui.Action     // what picking it does, unless spec is set
	spec               *options.Spec // picking it opens this option's own list or input
}

type palette struct {
	o             options.Options
	t             theme.Theme
	width, height int

	input    textinput.Model
	open     *options.Spec // the option being changed, nil on the first level
	direct   bool          // started at one option, so there is no first level to go back to
	items    []item        // what is listed now
	selected int           // -1 when a number is being typed
	err      string

	// Where the first level was, to come back to it.
	oldQuery    string
	oldSelected int
}

// NewPalette lists every option and command. Its frame is only the box; the app centres it.
func NewPalette(o options.Options, t theme.Theme) Screen {
	p := &palette{o: o}
	p.input = textinput.New()
	p.input.SetVirtualCursor(false)
	p.input.CharLimit = paletteLimit
	// Pasting comes from the terminal. The library's own way would start other programs.
	p.input.KeyMap.Paste.SetEnabled(false)
	p.input.Focus()
	p.SetTheme(t)
	p.refresh()
	return p
}

// NewPaletteAt starts at one option's list or number box. A toggle has neither, so it gives
// the normal palette, and so does an unknown ID.
func NewPaletteAt(o options.Options, optionID string, t theme.Theme) Screen {
	s := NewPalette(o, t)
	spec, ok := options.Find(optionID)
	if p, isPalette := s.(*palette); isPalette && ok && spec.Kind != options.KindToggle {
		p.enter(&spec)
		p.direct = true
	}
	return s
}

func (p *palette) Init() tea.Cmd { return nil }

func (p *palette) SetTheme(t theme.Theme) {
	p.t = t
	st := p.input.Styles()
	st.Focused = textinput.StyleState{Text: t.Text, Placeholder: t.Sub, Suggestion: t.Sub, Prompt: t.Main}
	st.Blurred = st.Focused
	st.Cursor = textinput.CursorStyle{Shape: tea.CursorBar, Blink: p.o.CaretBlink}
	p.input.SetStyles(st)
}

func (p *palette) SetSize(width, height int) {
	p.width, p.height = width, height
	p.layoutInput()
}

func (p *palette) boxWidth() int { return max(0, min(paletteWidth, p.width-4)) }

// inner is the space for text, inside the border and one space of padding.
func (p *palette) inner() int { return max(0, p.boxWidth()-4) }

func (p *palette) layoutInput() {
	p.input.Prompt = "> "
	if p.open != nil {
		p.input.Prompt = ansi.Truncate(p.open.Title, max(1, p.inner()/2), "…") + " > "
	}
	// One cell is for the cursor after the last letter.
	p.input.SetWidth(max(1, p.inner()-lipgloss.Width(p.input.Prompt)-1))
}

func (p *palette) Update(msg tea.Msg) ([]ui.Action, tea.Cmd) {
	switch msg := msg.(type) {
	case ui.Action:
		if msg.Kind != ui.None {
			return []ui.Action{msg}, nil
		}
		if i, err := strconv.Atoi(msg.Value); msg.ID == rowZone && err == nil && i >= 0 && i < len(p.items) {
			p.selected = i
			return p.pick(), nil
		}
		return nil, nil
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			p.selected = max(0, p.selected-1)
		case tea.MouseWheelDown:
			p.selected = min(len(p.items)-1, p.selected+1)
		}
		return nil, nil
	case tea.PasteMsg:
		return nil, p.edit(tea.PasteMsg{Content: Clean(msg.Content)})
	case tea.KeyPressMsg:
		msg.Text = Clean(msg.Text)
		switch msg.String() {
		case "ctrl+c":
			return []ui.Action{{Kind: ui.Quit}}, nil
		case "esc":
			if p.open == nil || p.direct {
				return []ui.Action{{Kind: ui.Close}}, nil
			}
			p.back()
			return nil, nil
		case "up", "ctrl+p":
			p.move(-1)
			return nil, nil
		case "down", "ctrl+n":
			p.move(1)
			return nil, nil
		case "enter":
			return p.pick(), nil
		}
		return nil, p.edit(msg)
	}
	return nil, p.edit(msg)
}

// edit passes a message to the text field and filters again if the text changed.
func (p *palette) edit(msg tea.Msg) tea.Cmd {
	before := p.input.Value()
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	if p.input.Value() != before {
		p.err = ""
		p.refresh()
	}
	return cmd
}

// move goes up or down and wraps around.
func (p *palette) move(by int) {
	n := len(p.items)
	switch {
	case n == 0:
	case p.selected < 0 && by < 0:
		p.selected = n - 1
	default:
		p.selected = (p.selected + by + n) % n
	}
	p.err = ""
}

func (p *palette) typingNumber() bool { return p.open != nil && p.open.Kind == options.KindInt }

// pick does what the selected line says. Close comes first, so whatever follows happens
// on the screen underneath.
func (p *palette) pick() []ui.Action {
	if p.selected >= 0 && p.selected < len(p.items) {
		it := p.items[p.selected]
		if it.spec != nil {
			p.enter(it.spec)
			return nil
		}
		return p.finish(it.action)
	}
	if p.typingNumber() {
		return p.finish(ui.Action{Kind: ui.Set, ID: p.open.ID, Value: strings.TrimSpace(p.input.Value())})
	}
	return nil // nothing matches the filter
}

func (p *palette) finish(a ui.Action) []ui.Action {
	switch a.Kind {
	case ui.Quit:
		return []ui.Action{a}
	case ui.Set:
		if err := p.o.Set(a.ID, a.Value); err != nil {
			p.err = err.Error()
			return nil
		}
		a.Value = p.o.Get(a.ID)
	}
	return []ui.Action{{Kind: ui.Close}, a}
}

// enter opens the second level for one option.
func (p *palette) enter(spec *options.Spec) {
	p.oldQuery, p.oldSelected = p.input.Value(), p.selected
	p.open = spec
	p.input.SetValue("")
	p.layoutInput()
	p.refresh()
	if p.typingNumber() {
		return
	}
	for i, it := range p.items {
		if it.action.Value == p.o.Get(spec.ID) {
			p.selected = i
		}
	}
}

func (p *palette) back() {
	p.open, p.err = nil, ""
	p.input.SetValue(p.oldQuery)
	p.input.CursorEnd()
	p.layoutInput()
	p.refresh()
	p.selected = min(p.oldSelected, len(p.items)-1)
}

// refresh lists what matches the text field.
func (p *palette) refresh() {
	query := p.input.Value()
	p.selected = 0
	switch {
	case p.open == nil:
		p.items = filter(p.firstLevel(), query)
	case p.typingNumber():
		// The text is the number itself, so it does not filter. Presets are only a shortcut.
		p.items, p.selected = nil, -1
		if query == "" {
			p.items = p.choices()
		}
	default:
		p.items = filter(p.choices(), query)
	}
}

func (p *palette) firstLevel() []item {
	command := func(title, help, words string, a ui.Action) item {
		return item{title: title, help: help, search: title + " " + words, action: a}
	}
	// A command that also has a key shows it where the others show their value.
	withKey := func(key string, it item) item {
		it.value = key
		return it
	}
	items := []item{
		command("restart test", "start again with new words", "next new", ui.Action{Kind: ui.Restart}),
		command("single line look", "one moving line, word highlight", "tape", ui.Action{Kind: ui.Look, ID: "single"}),
		command("default look", "wrapped lines, letter highlight", "normal", ui.Action{Kind: ui.Look, ID: "default"}),
		withKey("ctrl+t", command("personal bests", "your best result for every test", "records scores", ui.Action{Kind: ui.Open, ID: "bests"})),
		withKey("ctrl+s", command("settings", "every option on a few pages", "options preferences", ui.Action{Kind: ui.Open, ID: "settings"})),
		withKey("ctrl+g", command("help", "keys, commands and files", "about credits", ui.Action{Kind: ui.Open, ID: "help"})),
		command("quit slyde", "bye", "exit close", ui.Action{Kind: ui.Quit}),
	}
	for _, spec := range options.Specs() {
		it := item{title: spec.Title, value: title(spec, p.o.Get(spec.ID)), help: spec.Help}
		words := []string{spec.Title, spec.Group}
		for _, c := range spec.Choices {
			words = append(words, c.Title, c.Value)
		}
		it.search = strings.ToLower(strings.Join(words, " "))
		if spec.Kind == options.KindToggle {
			it.action = ui.Action{Kind: ui.Set, ID: spec.ID, Value: flipped(p.o.Get(spec.ID))}
		} else {
			it.spec = &spec
		}
		items = append(items, it)
	}
	return items
}

// choices lists the values of the open option.
func (p *palette) choices() []item {
	var items []item
	for _, c := range p.open.Choices {
		it := item{
			title:  c.Title,
			help:   p.open.Help,
			search: strings.ToLower(c.Title + " " + c.Value),
			action: ui.Action{Kind: ui.Set, ID: p.open.ID, Value: c.Value},
		}
		if c.Value == p.o.Get(p.open.ID) {
			it.value = "current"
		}
		items = append(items, it)
	}
	return items
}

// filter keeps items that contain every typed word. Items whose title matches come first.
func filter(items []item, query string) []item {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return items
	}
	all := func(text string) bool {
		return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) })
	}
	var inTitle, elsewhere []item
	for _, it := range items {
		switch {
		case all(strings.ToLower(it.title)):
			inTitle = append(inTitle, it)
		case all(it.search):
			elsewhere = append(elsewhere, it)
		}
	}
	return append(inTitle, elsewhere...)
}

// title is the text shown for an option's value.
func title(spec options.Spec, value string) string {
	for _, c := range spec.Choices {
		if c.Value == value {
			return c.Title
		}
	}
	return value
}

func flipped(value string) string {
	if value == "on" {
		return "off"
	}
	return "on"
}

// note is the line at the bottom of the box.
func (p *palette) note() string {
	switch {
	case p.err != "":
		return p.err
	case p.typingNumber():
		return fmt.Sprintf("type a number from %d to %d, now %s", p.open.Min, p.open.Max, p.o.Get(p.open.ID))
	case len(p.items) == 0:
		return "nothing matches"
	case p.selected >= 0 && p.selected < len(p.items):
		return p.items[p.selected].help
	}
	return ""
}

func (p *palette) Frame() ui.Frame {
	width, inner := p.boxWidth(), p.inner()
	if inner < 1 || p.height < 3 {
		return ui.Frame{}
	}
	// Two lines of border and the text field are always there. The note and the blank
	// lines around the list go first when the window is short.
	noteRows, chrome := 0, 3
	if p.height >= 11 {
		noteRows = 1
		if inner < 54 {
			noteRows = 2 // long notes need a second line
		}
		chrome += 2 + noteRows
	}
	rows := max(0, min(paletteRows, p.height-chrome))
	tall := noteRows > 0

	// A number's range and a mistake must always be readable, so they may take lines from the
	// list. The box itself keeps its size.
	note := strings.Split(ansi.Wrap(p.note(), inner, ""), "\n")
	if tall || p.typingNumber() || p.err != "" {
		space := rows + noteRows
		noteRows = max(noteRows, min(len(note), space))
		rows = space - noteRows
	}

	content := []string{p.input.View()}
	if tall {
		content = append(content, "")
	}
	// The box keeps its size while filtering, so nothing jumps.
	first := max(0, min(p.selected-rows/2, len(p.items)-rows))
	var zones []ui.Zone
	for i := first; i < first+rows; i++ {
		if i >= len(p.items) {
			content = append(content, "")
			continue
		}
		zones = append(zones, ui.Zone{X: 1, Y: len(content) + 1, W: width - 2, H: 1,
			Action: ui.Action{ID: rowZone, Value: strconv.Itoa(i)}})
		content = append(content, p.row(p.items[i], i == p.selected, inner))
	}
	if noteRows > 0 {
		style := p.t.Sub
		if p.err != "" {
			style = p.t.Error
		}
		if tall {
			content = append(content, "")
		}
		for _, line := range wrapped(p.note(), inner, noteRows) {
			content = append(content, style.Render(line))
		}
	}

	border := lipgloss.RoundedBorder()
	side := p.t.Sub.Render(border.Left)
	var b block
	b.add(p.t.Sub.Render(border.TopLeft + strings.Repeat(border.Top, width-2) + border.TopRight))
	for _, line := range content {
		b.add(side + " " + fit(line, inner) + " " + side)
	}
	b.add(p.t.Sub.Render(border.BottomLeft + strings.Repeat(border.Bottom, width-2) + border.BottomRight))
	b.zones = zones

	f := b.frame(0, 0, width, len(b.lines))
	if c := p.input.Cursor(); c != nil {
		c.X = min(c.X+2, width-2)
		c.Y++
		f.Cursor = c
	}
	return f
}

func (p *palette) row(it item, selected bool, width int) string {
	value := ansi.Truncate(it.value, width/2, "…")
	dot := dot(p.t, it.action.ID, it.action.Value)
	left := fit(it.title, width-lipgloss.Width(dot+value)-1)
	if selected {
		return dot + p.t.Main.Render(left+" "+value)
	}
	return dot + p.t.Text.Render(left) + " " + p.t.Sub.Render(value)
}
