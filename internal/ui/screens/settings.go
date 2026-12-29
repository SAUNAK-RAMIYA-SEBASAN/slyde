// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

const (
	settingsWidth = 56
	numberLimit   = 12 // room for a wrong number, so it is explained and not silently cut
	pageZone      = "page"
	focusZone     = "focus"
)

// row is one option on the settings page. huh keeps the value and reads the keys.
// We only draw it, because huh needs two lines for a choice and we want one.
type row struct {
	huh.Field // a *huh.Select[string] or a *huh.Input
	s         *settings
	spec      options.Spec
	value     *string // shared with the huh field
	focused   bool
}

func (r *row) Update(msg tea.Msg) (huh.Model, tea.Cmd) {
	m, cmd := r.Field.Update(msg)
	if f, ok := m.(huh.Field); ok {
		r.Field = f
	}
	return r, cmd
}

func (r *row) Focus() tea.Cmd {
	r.focused = true
	return r.Field.Focus()
}

func (r *row) Blur() tea.Cmd {
	r.focused = false
	return r.Field.Blur()
}

// WithWidth gets the width of the whole row. The huh field only fills the value column.
func (r *row) WithWidth(width int) huh.Field {
	r.Field.WithWidth(max(2, r.s.valueWidth()))
	return r
}

func (r *row) View() string {
	t := r.s.t
	name := t.Main.Render(ansi.Truncate(r.spec.Title, r.s.titleWidth(), "…"))
	dot := dot(t, r.spec.ID, *r.value)
	value := ansi.Truncate(r.shown(), r.s.valueWidth()-lipgloss.Width(dot), "…")
	switch {
	case !r.focused || r.s.onGroups:
		name = t.Text.Render(ansi.Truncate(r.spec.Title, r.s.titleWidth(), "…"))
		value = dot + t.Sub.Render(value)
	case r.spec.Kind == options.KindInt:
		// huh fills the whole column. Keep only the number and the cell for the cursor.
		cells := min(lipgloss.Width(*r.value)+1, r.s.valueWidth())
		value = t.Accent.Render("[") + ansi.Truncate(r.Field.View(), cells, "") + t.Accent.Render("]")
	default:
		value = t.Accent.Render("‹ ") + dot + t.Main.Render(value) + t.Accent.Render(" ›")
	}
	// Names touch the left edge and values the right edge, so the page is always equally wide.
	gap := max(0, r.s.blockWidth()-lipgloss.Width(name)-lipgloss.Width(value))
	return name + strings.Repeat(" ", gap) + value
}

func (r *row) shown() string {
	if r.spec.Kind == options.KindInt {
		return *r.value
	}
	return title(r.spec, *r.value)
}

// load copies the saved value into the huh field.
func (r *row) load(value string) {
	*r.value = value
	switch f := r.Field.(type) {
	case *huh.Select[string]:
		f.Value(r.value)
	case *huh.Input:
		f.Value(r.value)
	}
}

type page struct {
	name    string
	rows    []*row
	current int
}

type settings struct {
	o             options.Options
	t             theme.Theme
	width, height int
	form          *huh.Form
	styles        *huh.Styles // for the current theme, nil until needed
	pages         []page
	page          int
	onGroups      bool // the row of group names is chosen, not an option
	start         tea.Cmd
}

// NewSettings shows every option, one page per group. Changes are reported at once.
func NewSettings(o options.Options, t theme.Theme) Screen {
	s := &settings{o: o, t: t}
	for _, spec := range options.Specs() {
		if n := len(s.pages); n == 0 || s.pages[n-1].name != spec.Group {
			s.pages = append(s.pages, page{name: spec.Group})
		}
		p := &s.pages[len(s.pages)-1]
		p.rows = append(p.rows, s.newRow(spec))
	}
	var groups []*huh.Group
	for _, p := range s.pages {
		var fields []huh.Field
		for _, r := range p.rows {
			fields = append(fields, r)
		}
		groups = append(groups, huh.NewGroup(fields...))
	}
	s.form = huh.NewForm(groups...).
		WithShowHelp(false).
		WithShowErrors(false).
		WithTheme(huh.ThemeFunc(s.huhTheme))
	// huh focuses the first field here, so the first picture is already right.
	s.start = s.form.Init()
	return s
}

func (s *settings) newRow(spec options.Spec) *row {
	value := s.o.Get(spec.ID)
	r := &row{s: s, spec: spec, value: &value}
	if spec.Kind == options.KindInt {
		r.Field = huh.NewInput().Key(spec.ID).Prompt("").CharLimit(numberLimit).Value(r.value).
			Validate(func(v string) error {
				check := s.o
				return check.Set(spec.ID, v)
			})
		return r
	}
	choices := spec.Choices
	if spec.Kind == options.KindToggle {
		choices = []options.Choice{{Value: "off", Title: "off"}, {Value: "on", Title: "on"}}
	}
	var list []huh.Option[string]
	for _, c := range choices {
		list = append(list, huh.NewOption(c.Title, c.Value))
	}
	r.Field = huh.NewSelect[string]().Key(spec.ID).Inline(true).Options(list...).Value(r.value)
	return r
}

// huhTheme gives huh our styles. huh asks many times for every key, so they are built once per theme.
func (s *settings) huhTheme(isDark bool) *huh.Styles {
	if s.styles != nil {
		return s.styles
	}
	st := huh.ThemeBase(isDark)
	plain := lipgloss.NewStyle()
	st.FieldSeparator = plain.SetString("\n")
	for _, f := range []*huh.FieldStyles{&st.Focused, &st.Blurred} {
		f.Base = plain
		f.TextInput = huh.TextInputStyles{Placeholder: s.t.Sub, Prompt: s.t.Main, Text: s.t.Main}
	}
	s.styles = st
	return st
}

func (s *settings) Init() tea.Cmd { return s.start }

func (s *settings) SetTheme(t theme.Theme) {
	s.t, s.styles = t, nil
	s.redraw()
}

func (s *settings) SetSize(width, height int) {
	s.width, s.height = width, height
	s.form.WithWidth(max(1, s.blockWidth())).WithHeight(max(1, s.listHeight()))
	s.redraw()
}

// redraw makes huh rebuild its list, which it only does when it gets a message.
func (s *settings) redraw() { s.send(nil) }

func (s *settings) send(msg tea.Msg) tea.Cmd {
	m, cmd := s.form.Update(msg)
	if f, ok := m.(*huh.Form); ok {
		s.form = f
	}
	return cmd
}

func (s *settings) blockWidth() int { return max(0, min(settingsWidth, s.width-2)) }

func (s *settings) titleWidth() int { return min(24, max(1, s.blockWidth()/2)) }

// valueWidth is the room for a value between its two arrows.
func (s *settings) valueWidth() int { return max(1, s.blockWidth()-s.titleWidth()-4) }

func (s *settings) noteRows() int {
	if s.blockWidth() < settingsWidth {
		return 2
	}
	return 1
}

// showTitle and roomy drop the least useful lines first when the window is short.
func (s *settings) showTitle() bool { return s.height >= 24 }
func (s *settings) roomy() bool     { return s.height >= 11 }

func (s *settings) listHeight() int {
	used := 1 + s.noteRows() // page names and the note
	if s.roomy() {
		used += 4 // blank, blank, blank, hints
	}
	if s.showTitle() {
		used += 2
	}
	longest := 0
	for _, p := range s.pages {
		longest = max(longest, len(p.rows))
	}
	return max(1, min(longest, s.height-used))
}

func (s *settings) focusedRow() *row {
	p := s.pages[s.page]
	return p.rows[p.current]
}

func (s *settings) Update(msg tea.Msg) ([]ui.Action, tea.Cmd) {
	switch msg := msg.(type) {
	case ui.Action:
		return s.clicked(msg)
	case tea.WindowSizeMsg:
		return nil, nil // the app calls SetSize
	case options.Options:
		return nil, nil // changes made here are already known
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			return s.up()
		case tea.MouseWheelDown:
			return s.down()
		}
		return nil, nil
	case tea.PasteMsg:
		if s.onGroups || s.focusedRow().spec.Kind != options.KindInt {
			return nil, nil
		}
		return nil, s.send(tea.PasteMsg{Content: strings.TrimSpace(Clean(msg.Content))})
	case tea.KeyPressMsg:
		return s.key(msg)
	}
	return nil, s.send(msg)
}

// key decides first and lets huh see only what changes a value. huh's own way of moving on
// would close the form after the last field.
func (s *settings) key(msg tea.KeyPressMsg) ([]ui.Action, tea.Cmd) {
	msg.Text = Clean(msg.Text)
	number := s.focusedRow().spec.Kind == options.KindInt
	previous, next := (s.page+len(s.pages)-1)%len(s.pages), (s.page+1)%len(s.pages)
	switch msg.String() {
	case "ctrl+c":
		return []ui.Action{{Kind: ui.Quit}}, nil
	case "esc":
		return []ui.Action{{Kind: ui.Close}}, nil
	case "up", "ctrl+p":
		return s.up()
	case "down", "ctrl+n":
		return s.down()
	case "tab", "pgdown":
		return s.openPage(next)
	case "shift+tab", "pgup":
		return s.openPage(previous)
	}
	if s.onGroups {
		switch msg.String() {
		case "left":
			return s.openPage(previous)
		case "right":
			return s.openPage(next)
		case "enter":
			return s.focus(0)
		}
		return nil, nil
	}
	switch msg.String() {
	case "enter", "space":
		if number {
			if msg.String() == "enter" && s.problem() == "" {
				saved := s.settle() // also on the last row, where there is no next one
				_, cmd := s.down()
				return saved, cmd
			}
			return nil, nil
		}
		msg = tea.KeyPressMsg{Code: tea.KeyRight}
	case "left", "right":
	case "ctrl+v":
		return nil, nil // the terminal pastes; huh's own way would start other programs
	default:
		if !number {
			return nil, nil
		}
	}
	cmd := s.send(msg)
	if number {
		return nil, cmd // saved on enter or when the field is left, see settle
	}
	return s.changed(), cmd
}

// changed returns a Set action if the focused row now holds a new, valid value.
func (s *settings) changed() []ui.Action {
	r := s.focusedRow()
	before := s.o.Get(r.spec.ID)
	if err := s.o.Set(r.spec.ID, *r.value); err != nil {
		return nil
	}
	after := s.o.Get(r.spec.ID)
	if after == before {
		return nil
	}
	return []ui.Action{{Kind: ui.Set, ID: r.spec.ID, Value: after}}
}

// problem says why the focused value is not accepted, or "".
func (s *settings) problem() string {
	check := s.o
	r := s.focusedRow()
	if err := check.Set(r.spec.ID, *r.value); err != nil {
		return err.Error()
	}
	return ""
}

func (s *settings) clicked(a ui.Action) ([]ui.Action, tea.Cmd) {
	n, err := strconv.Atoi(a.Value)
	switch {
	case a.Kind == ui.None && a.ID == pageZone && err == nil:
		return s.openPage(n)
	case a.Kind == ui.None && a.ID == focusZone && err == nil:
		return s.focus(n)
	case a.Kind == ui.Set:
		for i, r := range s.pages[s.page].rows {
			if r.spec.ID == a.ID {
				left, cmd := s.focus(i) // may save a number that was being typed
				r.load(a.Value)
				s.redraw()
				return append(left, s.changed()...), cmd
			}
		}
		return nil, nil
	case a.Kind == ui.None:
		return nil, nil
	}
	return []ui.Action{a}, nil
}

// settle is called when a field is left. It saves a finished number and puts the old one back
// if it is not valid.
func (s *settings) settle() []ui.Action {
	actions := s.changed()
	r := s.focusedRow()
	if saved := s.o.Get(r.spec.ID); *r.value != saved {
		r.load(saved)
	}
	return actions
}

// up goes one row up. Above the first row are the group names.
func (s *settings) up() ([]ui.Action, tea.Cmd) {
	if current := s.pages[s.page].current; current > 0 {
		return s.focus(current - 1)
	}
	if s.onGroups {
		return nil, nil
	}
	actions := s.settle()
	s.onGroups = true
	s.redraw()
	return actions, nil
}

// down goes one row down and stops at the last one.
func (s *settings) down() ([]ui.Action, tea.Cmd) {
	if s.onGroups {
		return s.focus(0)
	}
	return s.focus(s.pages[s.page].current + 1)
}

// focus chooses an option on the open page.
func (s *settings) focus(i int) ([]ui.Action, tea.Cmd) {
	if s.onGroups {
		s.onGroups = false
		s.redraw()
	}
	return s.moveTo(i)
}

func (s *settings) moveTo(i int) ([]ui.Action, tea.Cmd) {
	p := &s.pages[s.page]
	i = max(0, min(i, len(p.rows)-1))
	if i == p.current {
		return nil, nil // not left, so a number being typed stays as it is
	}
	actions := s.settle()
	var cmds []tea.Cmd
	for ; p.current < i; p.current++ {
		cmds = append(cmds, s.form.NextField())
	}
	for ; p.current > i; p.current-- {
		cmds = append(cmds, s.form.PrevField())
	}
	return actions, tea.Batch(cmds...)
}

func (s *settings) openPage(i int) ([]ui.Action, tea.Cmd) {
	i = max(0, min(i, len(s.pages)-1))
	if i == s.page {
		return nil, nil
	}
	actions := s.settle()
	var cmds []tea.Cmd
	for ; s.page < i; s.page++ {
		cmds = append(cmds, s.form.NextGroup())
	}
	for ; s.page > i; s.page-- {
		cmds = append(cmds, s.form.PrevGroup())
	}
	if s.onGroups {
		_, cmd := s.moveTo(0) // the group names are above the first row
		cmds = append(cmds, cmd)
	}
	return actions, tea.Batch(cmds...)
}

func (s *settings) Frame() ui.Frame {
	if s.width <= 0 || s.height <= 0 {
		return ui.Frame{}
	}
	var b block
	if s.showTitle() {
		b.addCentred(text(s.t.Sub.Render(s.t.Icons.Settings+" settings")), s.width)
		b.add("")
	}
	b.addCentred(s.pageNames(), s.width)
	if s.roomy() {
		b.add("")
	}
	b.addCentred(s.list(), s.width)
	if s.roomy() {
		b.add("")
	}
	note, style := s.note(), s.t.Sub
	if p := s.problem(); p != "" {
		note, style = p, s.t.Error
	}
	for _, line := range wrapped(note, s.blockWidth(), s.noteRows()) {
		b.addCentred(text(style.Render(line)), s.width)
	}
	if s.roomy() {
		b.add("")
		b.addCentred(text(lastHints(s.t, s.blockWidth(), s.keysHere()...)), s.width)
	}
	return b.frame(0, (s.height-len(b.lines))/2, s.width, s.height)
}

// keysHere lists what the keys do where the user is now.
func (s *settings) keysHere() []string {
	switch {
	case s.onGroups:
		return []string{"←→", "change group", "↓", "options", "esc", "close"}
	case s.focusedRow().spec.Kind == options.KindInt:
		return []string{"↑↓", "move", "enter", "save", "tab", "group", "esc", "close"}
	}
	return []string{"↑↓", "move", "←→", "change", "tab", "group", "esc", "close"}
}

// pageNames shows all pages, or only the current one when they do not fit. Arrows stand around
// the name when this row is chosen, just as they do around a chosen value.
func (s *settings) pageNames() block {
	var b block
	left, right := "  ", "  "
	if s.onGroups {
		left, right = s.t.Accent.Render("‹ "), s.t.Accent.Render(" ›")
	}
	line, x := "", 2
	for i, p := range s.pages {
		// Three cells between names. The arrows use two of them, so the names never move.
		switch {
		case i == s.page && i > 0:
			line += " " + left + s.t.Main.Render(p.name)
		case i == s.page:
			line += left + s.t.Main.Render(p.name)
		case i == 0:
			line += "  " + s.t.Sub.Render(p.name)
		case i == s.page+1:
			line += right + " " + s.t.Sub.Render(p.name)
		default:
			line += "   " + s.t.Sub.Render(p.name)
		}
		if i > 0 {
			x += 3
		}
		w := lipgloss.Width(p.name)
		b.zones = append(b.zones, ui.Zone{X: x, W: w, H: 1, Action: ui.Action{ID: pageZone, Value: strconv.Itoa(i)}})
		x += w
	}
	if s.page == len(s.pages)-1 {
		line += right
	} else {
		line += "  "
	}
	if x+2 <= s.blockWidth() {
		b.add(line)
		return b
	}
	n := len(s.pages)
	count := fmt.Sprintf(" %d/%d", s.page+1, n)
	name := s.pages[s.page].name
	b.add(left + s.t.Main.Render(name) + s.t.Sub.Render(count) + right)
	end := 2 + lipgloss.Width(name+count)
	b.zones = []ui.Zone{
		{X: 0, W: 2, H: 1, Action: ui.Action{ID: pageZone, Value: strconv.Itoa((s.page + n - 1) % n)}},
		{X: 2, W: end, H: 1, Action: ui.Action{ID: pageZone, Value: strconv.Itoa((s.page + 1) % n)}},
	}
	return b
}

// list is huh's scrolling list, with our click areas on top.
func (s *settings) list() block {
	height := s.listHeight()
	lines := strings.Split(s.form.View(), "\n")
	b := block{lines: make([]string, height)}
	copy(b.lines, lines)

	p := s.pages[s.page]
	// huh scrolls the focused row to the top, as far as the list allows.
	first := max(0, min(p.current, len(p.rows)-height))
	for y := 0; y < height && first+y < len(p.rows); y++ {
		r := p.rows[first+y]
		b.zones = append(b.zones, ui.Zone{Y: y, W: s.blockWidth(), H: 1,
			Action: ui.Action{ID: focusZone, Value: strconv.Itoa(first + y)}})
		if r.spec.Kind != options.KindInt {
			b.zones = append(b.zones, ui.Zone{X: s.titleWidth(), Y: y, W: s.blockWidth() - s.titleWidth(), H: 1,
				Action: ui.Action{Kind: ui.Set, ID: r.spec.ID, Value: r.next()}})
		}
	}
	return b
}

// next is the value after the current one, going round.
func (r *row) next() string {
	if r.spec.Kind == options.KindToggle {
		return flipped(*r.value)
	}
	for i, c := range r.spec.Choices {
		if c.Value == *r.value {
			return r.spec.Choices[(i+1)%len(r.spec.Choices)].Value
		}
	}
	return *r.value
}

// note explains the focused option.
func (s *settings) note() string {
	if s.onGroups {
		return "choose a group of options"
	}
	r := s.focusedRow()
	if r.spec.Kind == options.KindInt {
		if *r.value != s.o.Get(r.spec.ID) {
			return "enter saves " + *r.value + ", esc drops it"
		}
		return fmt.Sprintf("%s (%d to %d)", r.spec.Help, r.spec.Min, r.spec.Max)
	}
	if lipgloss.Width(r.shown()) > s.valueWidth() {
		return r.shown() // it was cut short in the list
	}
	return r.spec.Help
}
