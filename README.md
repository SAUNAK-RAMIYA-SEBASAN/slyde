<p align="center">
  <img src="assets/banner.svg" alt="slyde, a minimal, offline typing test for your terminal" width="100%">
</p>

<p align="center">
  <a href="https://github.com/SAUNAK-RAMIYA-SEBASAN/slyde/actions/workflows/ci.yml"><img src="https://github.com/SAUNAK-RAMIYA-SEBASAN/slyde/actions/workflows/ci.yml/badge.svg?branch=main" alt="tests"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licence-GPL--3.0-c4a7e7?labelColor=191724" alt="licence: GPL-3.0"></a>
  <img src="https://img.shields.io/badge/runs%20on-Windows%20%7C%20macOS%20%7C%20Linux-9ccfd8?labelColor=191724" alt="runs on Windows, macOS and Linux">
</p>
<p align="center">
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white&labelColor=191724" alt="Go 1.27"></a>
  <a href="https://github.com/charmbracelet/bubbletea"><img src="https://img.shields.io/badge/Bubble%20Tea-v2-c4a7e7?labelColor=191724" alt="Bubble Tea v2"></a>
  <a href="https://github.com/charmbracelet/lipgloss"><img src="https://img.shields.io/badge/Lip%20Gloss-v2-eb6f92?labelColor=191724" alt="Lip Gloss v2"></a>
  <a href="https://github.com/charmbracelet/bubbles"><img src="https://img.shields.io/badge/Bubbles-v2-f6c177?labelColor=191724" alt="Bubbles v2"></a>
  <a href="https://github.com/charmbracelet/huh"><img src="https://img.shields.io/badge/Huh-v2-ebbcba?labelColor=191724" alt="Huh v2"></a>
  <a href="https://github.com/ebitengine/oto"><img src="https://img.shields.io/badge/Oto-v3-31748f?labelColor=191724" alt="Oto v3"></a>
</p>

slyde is a small typing test that lives in your terminal, inspired by [monkeytype](https://monkeytype.com). Open it, type, see how fast you were. There is no account, and it never goes online.

slyde uses your terminal's theme and font, so it already looks like the rest of your setup.

<p align="center">
  <img src="assets/typing.gif" alt="a ten word test in slyde, and its results" width="820">
</p>

<p align="center"><a href="assets/demo.webm">▶ Hear the keyboard sounds in a short video</a></p>

[demo.webm](https://github.com/user-attachments/assets/abb869c5-50e8-452b-884b-1188b464385c)

<p align="center"><b>⭐ If you like slyde or use it, <a href="https://github.com/SAUNAK-RAMIYA-SEBASAN/slyde">star the repo</a>. It helps other people find it.</b></p>

## What it does

- **Timed or word count tests**, with punctuation and numbers if you want them.
- **Results with a graph**: wpm, raw speed, accuracy, consistency and every mistake.
- **Personal bests** for each kind of test, kept on your computer.
- **Keyboard sounds** with a soft click for each key, and another sound for mistakes.
- **A keyboard on screen** that lights up as you type.
- **Five main colours to pick from**, all taken from your terminal's theme.
- **Your own text**, from a file or another command.

## Install

**With Go** (1.27.5 or newer):

```
go install github.com/SAUNAK-RAMIYA-SEBASAN/slyde@latest
```

**Without Go:** download the file for your system from the [releases page](https://github.com/SAUNAK-RAMIYA-SEBASAN/slyde/releases), unpack it, and put `slyde` in a folder on your `PATH`. `checksums.txt` lets you check the download. The files are not signed, so Windows or macOS may ask you to confirm the first time.

**From the source:**

```
git clone https://github.com/SAUNAK-RAMIYA-SEBASAN/slyde
cd slyde
go install .
```

Then run `slyde`.

## Keys

| Key | What it does |
|---|---|
| `enter` | new test |
| `esc` | command palette, with every option and command |
| `ctrl+t` | personal bests |
| `ctrl+s` | settings |
| `ctrl+g` | help |
| `ctrl+backspace` or `ctrl+w` | delete a word |
| `ctrl+c` | quit |

The new test key can be changed to `tab` or `ctrl+r` in the settings. You can also click the words at the top with the mouse.

## Type your own text

```
slyde notes.txt
cat notes.txt | slyde
```

It takes plain UTF-8 text, up to 1 MiB and 5000 words. These scores are shown, but not kept as personal bests.

## A closer look

| Start | Results |
|---|---|
| ![the first screen, with the test types, words and keyboard](assets/home.png) | ![the results, with a speed graph](assets/results.png) |
| **Personal bests** | **Settings** |
| ![a table of personal bests](assets/bests.png) | ![the display settings](assets/settings.png) |

The colours here come from the Rosé Pine theme, with magenta as the main colour. Yours will look like your terminal. The icons need a [Nerd Font](https://www.nerdfonts.com): set "icons" to "nerd font" in the settings. Without one, slyde uses plain symbols.

### Single line mode

Prefer it calmer? The caret stays still and the words move past it. Press `esc` and pick "single line look".

<p align="center">
  <img src="assets/single-line.gif" alt="single line mode, with the words moving past the caret" width="820">
</p>

## Settings

Press `ctrl+s`, or press `esc` and type what you want to change. Everything is saved right away.

<p align="center">
  <img src="assets/palette.gif" alt="changing the main colour in the command palette" width="820">
</p>

Settings, personal bests and the error log are plain files on your computer. The help page (`ctrl+g`) shows where the settings and the log are, and `bests.json` is next to the settings. Set `SLYDE_HOME` to keep them all in a folder you choose.

## Private and safe

slyde has no network code and never starts other programs. What you type is never saved or logged.

## Build and test

```
go build .
go test ./...
```

## Credits

- [monkeytype](https://github.com/monkeytypegame/monkeytype) for the idea, the English word list and the sounds (GPL-3.0).
- [Charm](https://github.com/charmbracelet) for Bubble Tea, Lip Gloss, Bubbles, Huh and Log.
- [Oto](https://github.com/ebitengine/oto) for the sound output.

## Licence

Copyright © 2026 [SAUNAK-RAMIYA-SEBASAN](https://github.com/SAUNAK-RAMIYA-SEBASAN). slyde is free software under the [GPL-3.0](LICENSE), with the credit term in [NOTICE](NOTICE). The licences of the libraries it uses are in [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt).

**Using slyde in your work?** If you share something built on its code, you must keep the credit to slyde and release it under GPL-3.0. If it only inspired you, a link back would be lovely.
