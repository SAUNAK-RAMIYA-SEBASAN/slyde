# slyde plan

## Status

- [x] **Step 1:** write the contract, rules, briefs and docs.
- [x] **Step 2:** prove the risky parts. Clicks and held keys confirmed by the user.
- [x] **Step 3:** start the workers. All four finished.
- [x] **Step 4:** join, review and fix. All reviews passed.
- [x] **Step 5:** test the real app. Tested by the lead and by the user in WezTerm; everything found was fixed and reviewed.
- [x] **Step 6:** help page title, colour dots, and the final report.
- [x] **Last batch:** single line fade, security review, README with pictures, licence notices. Next: the first release, `v1.0.0`.

Each step needs the user's approval before it starts.

## What v1 does

- **Tests:** time 15/30/60/120/custom, words 10/25/50/100/custom, common English words, normal difficulty, punctuation and numbers.
- **Typing screen:** wrapped lines or one moving line, with options for highlighting, caret, counter, keymap, hints, typos and colours.
- **Stop on error:** off, letter or word. Shown above the words and on the results page.
- **Sound:** nk creams clicks and the damage error sound.
- **Results:** wpm, accuracy, raw, characters, consistency, time, test type, personal best and a graph.
- **Invalid tests:** under 50% accuracy, under 2 seconds, or idle for more than half the test.
- **Settings:** command palette on Esc, and a settings page built with huh. Both use one shared option list.
- **Personal bests page:** the best of every kind of test, on Ctrl+T.
- **Colours:** the terminal's own, shown as six dots on the home screen, with a choice of main colour.
- **Your own text:** `slyde file.txt` or `cat file.txt | slyde`.
- **Keyboard and mouse**, in-app help, `--help` and `--version`.
- Windows, macOS and Linux, fully offline, one file to run.

## Not in v1

Drag and drop, quotes, zen, themes, accounts, other languages, replay, pace caret, minimum speed or accuracy, result history.

## Decisions

- **Terminal cursor, not a drawn one.** It cannot glide between letters, because terminals move in whole cells. So harmonica is not needed.
- **huh for settings only.** It builds forms. It does not store logs.
- **charm log for the error log.**
- **Bests in one small JSON file.** No database.
- **Sounds and word list from monkeytype**, so slyde is GPL-3.0 and credits them.
- **Lit keys fade after 120 ms** where the terminal does not report key releases.

## Who builds what

| Worker | Builds | Reviewed by |
|---|---|---|
| core | typing rules, scoring, words, file and pipe input | lead |
| system | sound, saved settings, bests, error log, CI | lead |
| typing | the typing screen | core |
| screens | results, graph, palette, settings, help | system |
| lead | shared options, theme, app, `main.go`, docs, joining it all | everyone's tests |

## Steps

### Step 2: prove the risky parts
Small throwaway programs, kept outside the project.
1. How long after a key press the click is heard, and the right buffer sizes.
2. Reading the keyboard while text is piped in, on Windows.
3. Which key releases arrive through WezTerm and Herdr.
4. That the word list and sound files download correctly and what format each sound is in.

Findings go into `CONTRACT.md` and `docs/LIBRARIES.md`.

### Step 3: start the workers
1. The lead writes `go.mod`, `options`, `ui` and `ui/theme`.
2. Open Herdr panes for core, system, typing and screens, without taking the user's focus.
3. Open one more pane that keeps the build and tests running.
4. The user answers any permission prompts in the worker panes.

### Step 4: join, review and fix
1. The lead writes `app` and `main.go`.
2. core reviews typing. system reviews screens. typing reviews the lead's code. The lead reviews core and system.
3. The owner of each part fixes the findings, and the same reviewer checks every fix (`CONTRACT.md` section 16).
4. The workers stay open until step 5 has passed.

Also in this step, from the workers' reports:
- Accept UTF-16 text, which Windows PowerShell writes. Skip emoji instead of refusing the file.
- Clicking `custom` opens the number box directly.
- Pass clicks to the open screen first, as `screens.md` explains, and add that rule to the contract.
- `main.go` needs `var version = "dev"` for release builds.
- Add `.gitattributes`, so Windows checkouts keep the same line endings.
- Update the contract with the choices the workers made that we keep.

### Step 5: test the real app
Run it in a pane and check: every mode, every option, resizing, tiny windows, bad files, piped text, fast typing, damaged settings, no audio device, and the limits in `CONTRACT.md` section 14.

### Step 6: report
What works, what could not be checked, what was left out, and the git commands to run.
macOS and Linux are only checked once the user pushes and CI runs. CI cannot judge how sound feels.
