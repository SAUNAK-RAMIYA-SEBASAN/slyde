// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Skip("this system does not allow symbolic links: ", err)
	}
}

func mkdir(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func isLink(t *testing.T, path string) bool {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode()&os.ModeSymlink != 0
}

// Each case makes links in root/config that lead to root/dotfiles/real-<name>.
func TestSavingKeepsLinks(t *testing.T) {
	up := filepath.Join("..", "dotfiles")
	for name, makeLink := range map[string]func(t *testing.T, root, file string){
		"absolute": func(t *testing.T, root, file string) {
			link(t, filepath.Join(root, "dotfiles", "real-"+file), filepath.Join(root, "config", file))
		},
		"relative": func(t *testing.T, root, file string) {
			link(t, filepath.Join(up, "real-"+file), filepath.Join(root, "config", file))
		},
		"chain": func(t *testing.T, root, file string) {
			other := mkdir(t, filepath.Join(root, "other", "deep"))
			link(t, filepath.Join("..", up, "real-"+file), filepath.Join(other, file))
			link(t, filepath.Join("..", "other", "deep", file), filepath.Join(root, "config", "second-"+file))
			link(t, "second-"+file, filepath.Join(root, "config", file))
		},
	} {
		for _, targetExists := range []bool{true, false} {
			title := name + ", missing target"
			if targetExists {
				title = name
			}
			t.Run(title, func(t *testing.T) {
				root := t.TempDir()
				config, dotfiles := mkdir(t, filepath.Join(root, "config")), mkdir(t, filepath.Join(root, "dotfiles"))
				for _, file := range []string{settingsName, bestsName} {
					makeLink(t, root, file)
					if targetExists {
						write(t, dotfiles, "real-"+file, `{"version":1}`)
					}
				}
				before := listDir(config)

				s := open(t, config)
				o, err := s.LoadOptions()
				if err != nil {
					t.Fatal(err)
				}
				for _, volume := range []int{7, 8} { // the second save replaces our own file
					o.Volume = volume
					if err := s.SaveOptions(o); err != nil {
						t.Fatal(err)
					}
					if _, _, err := s.Submit("time-30", Best{WPM: float64(volume), At: noon}); err != nil {
						t.Fatal(err)
					}
				}

				for _, file := range []string{settingsName, bestsName} {
					if !isLink(t, filepath.Join(config, file)) {
						t.Errorf("%s is no longer a link", file)
					}
					if isLink(t, filepath.Join(dotfiles, "real-"+file)) {
						t.Errorf("real-%s became a link", file)
					}
				}
				for _, file := range []string{settingsName, bestsName} {
					if err := os.Rename(filepath.Join(dotfiles, "real-"+file), filepath.Join(dotfiles, file)); err != nil {
						t.Fatal(err)
					}
				}
				again := open(t, dotfiles) // read the real files, not the links
				if got, err := again.LoadOptions(); err != nil || got.Volume != 8 {
					t.Errorf("the real settings have volume %d, %v", got.Volume, err)
				}
				if b, _ := again.Best("time-30"); b.WPM != 8 {
					t.Errorf("the real best is %v", b.WPM)
				}
				if after := listDir(config); len(after) != len(before) {
					t.Errorf("config now holds %v", after)
				}
				if left := listDir(dotfiles); len(left) != 2 {
					t.Errorf("dotfiles now holds %v", left)
				}
			})
		}
	}
}

// ".." in a link is counted from the real folder, not from the linked one.
func TestLinkInsideALinkedFolder(t *testing.T) {
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "a", "b", "config"))
	link(t, filepath.Join("a", "b", "config"), filepath.Join(root, "config"))
	link(t, filepath.Join("..", "real.json"), filepath.Join(root, "config", settingsName))
	if err := open(t, filepath.Join(root, "config")).SaveOptions(options.Default()); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(root, "a", "b"), "real.json") {
		t.Error("the file is not where the link points")
	}
	if exists(root, "real.json") {
		t.Error("the file is next to the linked folder")
	}
	if !isLink(t, filepath.Join(root, "config", settingsName)) {
		t.Error("the link is gone")
	}
}

func TestBadLinksGiveAnError(t *testing.T) {
	for name, targets := range map[string][2]string{ // where settings.json and other lead
		"to itself":        {settingsName, "nowhere"},
		"in a circle":      {"other", settingsName},
		"folder missing":   {filepath.Join("missing", "x.json"), "nowhere"},
		"through a circle": {filepath.Join("other", "x.json"), "other"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			link(t, targets[0], filepath.Join(dir, settingsName))
			link(t, targets[1], filepath.Join(dir, "other"))
			s := open(t, dir)
			o, _ := s.LoadOptions()
			o.Volume = 9
			start := time.Now()
			if err := s.SaveOptions(o); err == nil {
				t.Error("no error")
			} else {
				t.Log(err)
			}
			if took := time.Since(start); took > 2*time.Second {
				t.Errorf("took %v", took)
			}
			if got, _ := s.LoadOptions(); got.Volume != 9 {
				t.Error("the settings were not kept in memory")
			}
			if entries := listDir(dir); len(entries) != 2 || !isLink(t, filepath.Join(dir, settingsName)) {
				t.Errorf("the folder changed: %v", entries)
			}
		})
	}
}

func TestDamagedFileBehindALink(t *testing.T) {
	config, dotfiles := t.TempDir(), t.TempDir()
	real := filepath.Join(dotfiles, settingsName) // the same name, so only the folder tells them apart
	write(t, dotfiles, settingsName, "damaged")
	link(t, real, filepath.Join(config, settingsName))
	s := open(t, config)
	// The temp folder may have a second spelling, such as RUNNER~1 on Windows.
	shown, err := filepath.EvalSymlinks(real)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadOptions(); err == nil || !strings.Contains(err.Error(), shown+".bad") {
		t.Errorf("the error does not say where the file went: %v", err)
	}
	if b, _ := os.ReadFile(real + ".bad"); string(b) != "damaged" {
		t.Error("the damaged file was not kept")
	}
	if err := s.SaveOptions(options.Default()); err != nil {
		t.Fatal(err)
	}
	if !isLink(t, filepath.Join(config, settingsName)) || !exists(dotfiles, settingsName) {
		t.Error("the link was not kept")
	}
}
