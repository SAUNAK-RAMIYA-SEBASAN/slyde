// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Command slyde is a small typing test for the terminal.
package main

import (
	"os"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/app"
)

// version is set by release builds.
var version = "dev"

func main() {
	os.Exit(app.Main(os.Args[1:], version))
}
