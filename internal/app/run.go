// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/errlog"
	_ "github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/notmux" // must load before lipgloss
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/sound"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/source"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/store"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/screens"
)

const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2

	saveWait = 2 * time.Second
)

const usage = `slyde, a minimal, offline typing test for your terminal

  slyde                    start typing
  slyde notes.txt          type your own text file
  cat notes.txt | slyde    type text from another command

  -h, --help               show this help
  -v, --version            show the version

Inside slyde, press esc for every command and setting, or ctrl+g for help.
`

// request is what the command line asks for.
type request struct {
	help, version bool
	file          string
	stdin         bool // "-" was given
}

func parseArgs(args []string) (request, error) {
	var r request
	flags := true
	for _, a := range args {
		switch {
		case flags && a == "--":
			flags = false
			continue
		case flags && (a == "-h" || a == "--help"):
			r.help = true
			continue
		case flags && (a == "-v" || a == "--version"):
			r.version = true
			continue
		case flags && a != "-" && strings.HasPrefix(a, "-"):
			return r, fmt.Errorf("unknown option %q", a)
		case a == "":
			return r, errors.New("the file name is empty")
		}
		if r.file != "" || r.stdin {
			return r, errors.New("only one file at a time")
		}
		if flags && a == "-" {
			r.stdin = true
		} else {
			r.file = a
		}
	}
	return r, nil
}

// Main runs slyde and returns the exit code.
func Main(args []string, version string) int {
	r, err := parseArgs(args)
	switch {
	case err != nil:
		fmt.Fprintf(os.Stderr, "slyde: %v. try slyde --help\n", err)
		return exitUsage
	case r.help:
		fmt.Print(usage)
		return exitOK
	case r.version:
		fmt.Println("slyde", fullVersion(version))
		return exitOK
	}
	if !term.IsTerminal(os.Stdout.Fd()) {
		return fail(errors.New("the output is not a terminal, so there is nowhere to draw"))
	}
	text, err := loadText(r, os.Stdin, term.IsTerminal(os.Stdin.Fd()))
	if err != nil {
		return fail(err)
	}
	if !term.IsTerminal(os.Stdin.Fd()) {
		if err := useConsoleForKeys(); err != nil {
			return fail(fmt.Errorf("can't read the keyboard: %w", err))
		}
	}
	return start(text, fullVersion(version))
}

// fail reports an error. A path in it may hold escape codes, which must not reach the terminal.
func fail(err error) int {
	fmt.Fprintln(os.Stderr, "slyde:", screens.Clean(err.Error()))
	return exitError
}

// loadText returns the user's own text, or nil for a normal test. A file wins over a pipe.
func loadText(r request, stdin io.Reader, stdinIsTerminal bool) (*source.Text, error) {
	var t source.Text
	var err error
	switch {
	case r.file != "":
		t, err = source.FromFile(r.file)
	case !stdinIsTerminal:
		t, err = source.FromReader(stdin, "stdin")
	case r.stdin:
		return nil, errors.New("nothing is piped in. try: cat notes.txt | slyde")
	default:
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// fullVersion falls back to what `go install` recorded when no version was built in.
func fullVersion(v string) string {
	if v != "dev" {
		return v
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return v
}

// between matches the version Go makes up for a build that is not a release, such as
// v0.0.0-20261229121617-292938939f1d+dirty.
var between = regexp.MustCompile(`\d{14}-[0-9a-f]{12}|\+dirty$`)

// shortVersion is for the help page, where a made up version only gets in the way.
func shortVersion(v string) string {
	if between.MatchString(v) {
		return "dev"
	}
	return v
}

func start(text *source.Text, version string) int {
	stateDir, stateErr := store.StateDir()
	lg := errlog.Open(stateDir)
	defer lg.Close()
	lg.Error("find the log folder", stateErr)

	configDir, configErr := store.ConfigDir()
	lg.Error("find the settings folder", configErr)
	st, openErr := store.Open(configDir)
	lg.Error("open the settings folder", openErr)
	opts, loadErr := st.LoadOptions()
	lg.Error("load settings", loadErr)

	snd := sound.New(opts.SoundClick, opts.SoundError, opts.Volume)
	defer snd.Close()
	sv := newSaver(func(op string, err error) { lg.Error(op, err) })

	m := newModel(opts, st, lg, snd, sv, text)
	m.version = shortVersion(version)
	m.greet(openErr, loadErr)

	p := tea.NewProgram(m, tea.WithFPS(120))
	m.quit = p.Quit
	stop := make(chan struct{})
	go watchSize(stop, checkSizeEvery, func() (int, int, error) { return term.GetSize(os.Stdout.Fd()) }, m.drawn.Load, p.Send)
	_, err := p.Run()
	close(stop)

	lg.Error("save on quit", sv.finish(saveWait))
	lg.Error("sound", snd.Err())
	switch {
	case m.crashed:
		return failWithLog(errors.New("something went wrong and slyde had to stop"), lg)
	case errors.Is(err, tea.ErrInterrupted):
		return exitOK
	case err != nil:
		lg.Error("run", err)
		return failWithLog(err, lg)
	}
	return exitOK
}

// greet collects the messages shown at launch. Each fits the narrowest window.
func (m *model) greet(openErr, loadErr error) {
	if openErr != nil {
		m.notices = append(m.notices, "settings can't be saved here")
	}
	badValues := errors.Is(loadErr, store.ErrBadValues)
	if badValues {
		m.notices = append(m.notices, "wrong settings were reset")
		// Save the repaired settings, or this would come back at every start.
		o := m.opts
		m.repair = m.save("settings", func() error { return m.store.SaveOptions(o) })
	}
	if loadErr != nil && (!badValues || countErrors(loadErr) > 1) {
		// Never save here: the file may be fine but locked for a moment.
		m.notices = append(m.notices, "saved file problem, see log")
	}
	if m.text != nil && m.text.Truncated {
		m.notices = append(m.notices, fmt.Sprintf("using the first %d words", source.MaxWords))
	}
}

// countErrors counts what errors.Join put together. LoadOptions joins a problem with the
// settings and a problem with the bests.
func countErrors(err error) int {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		return len(joined.Unwrap())
	}
	return 1
}

func failWithLog(err error, lg *errlog.Log) int {
	if path := lg.Path(); path != "" {
		err = fmt.Errorf("%w. details are in %s", err, path)
	}
	return fail(err)
}
