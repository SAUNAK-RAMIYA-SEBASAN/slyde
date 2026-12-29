// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package sound

import (
	"os"
	"testing"
)

func TestOnlyLocalSoundServers(t *testing.T) {
	for in, want := range map[string]string{
		"":                               "",
		"unix:/mnt/wslg/PulseServer":     "unix:/mnt/wslg/PulseServer",
		"/run/user/1000/pulse/native":    "/run/user/1000/pulse/native",
		"{me}unix:/run/pulse/native":     "{me}unix:/run/pulse/native",
		"tcp:192.0.2.1:4713":             "",
		"tcp4:192.0.2.1":                 "",
		"tcp6:[2001:db8::1]:4713":        "",
		"{me}tcp:192.0.2.1":              "",
		"example.com":                    "",
		"localhost:4713":                 "",
		"{broken":                        "",
		"{me}":                           "",
		"tcp:192.0.2.1 unix:/tmp/pulse ": "unix:/tmp/pulse",
	} {
		if got := localServers(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}

	t.Setenv("PULSE_SERVER", "example.com")
	stayLocal()
	if v, set := os.LookupEnv("PULSE_SERVER"); set {
		t.Errorf("PULSE_SERVER is still %q", v)
	}
	t.Setenv("PULSE_SERVER", "example.com unix:/tmp/pulse")
	stayLocal()
	if got := os.Getenv("PULSE_SERVER"); got != "unix:/tmp/pulse" {
		t.Errorf("PULSE_SERVER is %q", got)
	}
}
