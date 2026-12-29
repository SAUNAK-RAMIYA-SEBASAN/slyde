// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// Loading the packages is enough to start tmux, so this runs the test program again with a
// tmux that leaves a mark.
func TestNeverStartsTmux(t *testing.T) {
	dir := t.TempDir()
	mark := filepath.Join(dir, "started")
	name, script := "tmux", "#!/bin/sh\necho x > \"$MARK\"\n"
	if runtime.GOOS == "windows" {
		name, script = "tmux.bat", "@echo x> \"%MARK%\"\r\n"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, "-test.run=^$")
	cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "MARK="+mark,
		"TMUX=/tmp/tmux,1,0", "TERM=xterm", "TTY_FORCE=1", "COLORTERM=", "WT_SESSION=", "NO_COLOR=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("tmux was started")
	}
}
