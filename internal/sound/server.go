// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package sound

import (
	"os"
	"strings"
)

// stayLocal keeps slyde offline on Linux. The sound library connects to whatever PULSE_SERVER
// names, which can be another computer. Without the variable it uses this computer's own server.
func stayLocal() {
	servers, set := os.LookupEnv("PULSE_SERVER")
	if !set {
		return
	}
	if local := localServers(servers); local != "" {
		os.Setenv("PULSE_SERVER", local)
	} else {
		os.Unsetenv("PULSE_SERVER")
	}
}

// localServers keeps the servers that are a socket file. Each may start with a {host name}.
func localServers(servers string) string {
	var out []string
	for _, s := range strings.Fields(servers) {
		address := s
		if strings.HasPrefix(s, "{") {
			_, after, closed := strings.Cut(s, "}")
			if !closed {
				continue // the library would crash on it
			}
			address = after
		}
		if strings.HasPrefix(address, "/") || strings.HasPrefix(address, "unix:") {
			out = append(out, s)
		}
	}
	return strings.Join(out, " ")
}
