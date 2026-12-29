# Mistakes and fixes

Read this before starting work. Add an entry whenever something goes wrong, so it happens once.
This is for people and agents building slyde. The app's own error log is separate (`CONTRACT.md`, section 9).

Newest first. Copy this form:

```
## YYYY-MM-DD: short title
- **Who:** lead, core, system, typing or screens
- **What happened:**
- **Cause:**
- **Fix:**
- **Next time:**
```

## 2026-12-29: four tests failed only on GitHub's Windows machine
- **Who:** lead, from the first CI run
- **What happened:** one test compared a folder name, and three needed a file that can't be read.
- **Cause:** the temp folder there has two spellings, `RUNNER~1` and `runneradmin`. And opening a file without sharing did not stop reading there; why is not known.
- **Fix:** compare with the name from `filepath.EvalSymlinks`. `block` also locks the contents of the file, and fails by itself if the file can still be read.
- **Next time:** run the tests once with `TMP` set to a short folder name. A test helper must check that it did its job.

## 2026-12-29: sound could go over the network
- **Who:** found by the security review
- **What happened:** on Linux the sound library connects to the server in `PULSE_SERVER`, which can be another computer.
- **Fix:** `stayLocal` in `internal/sound` keeps only socket files.
- **Next time:** for "never goes online", check which settings the libraries read.

## 2026-12-29: a library started tmux behind our back
- **Who:** found by the security review, cause completed by the lead
- **What happened:** inside tmux, starting slyde ran `tmux info` and waited for it without a limit. If tmux did not answer, slyde never started.
- **Cause:** `colorprofile` asks tmux about colours. Bubble Tea calls it, and lipgloss calls it while it is loaded, before `main`. We had only checked our own code for `os/exec`.
- **Fix:** `internal/notmux` hides `TMUX` and loads before both. A test runs the program with a fake `tmux`.
- **Next time:** "starts no programs" is about the whole program. Search the libraries for `exec.Command` too, also in package variables.

## 2026-12-29: text from outside reached the terminal by side doors
- **Who:** found by the security review
- **What happened:** pasted text and the help page were cleaned, but the text of a key press and the log path in an error message were not. A named pipe in place of the log stopped slyde from starting.
- **Fix:** both go through `screens.Clean`, and the log must be an ordinary file.
- **Next time:** when adding a rule for text or files, list every way in and every way out, and test each one.

## 2026-12-29: half-dimmed words and a text that looked off centre
- **Who:** typing
- **What happened:** the single moving line dimmed and cut words in the middle, and wrapped lines had more empty space on the right than on the left.
- **Cause:** the ends were counted in cells, not words, and the lines were centred by the room they could use, not by what was in them. The saved pictures showed both, but were only compared with themselves.
- **Fix:** whole words only, and lines centred by the longest one. A test now measures the empty space on both sides at every width from 30 to 220.
- **Next time:** measure what the eye sees in the finished picture. A saved picture only proves that nothing changed.

## 2026-12-29: held keys were only tested inside Herdr
- **Who:** lead
- **What happened:** holding a letter typed about 20 of them when the user ran slyde directly in WezTerm.
- **Cause:** the key test had run inside Herdr, which reports key releases. The notes called that "WezTerm, Herdr", as if both did. WezTerm alone reports none.
- **Fix:** the rhythm of a held key (a pause, then presses under 100 ms apart) now counts as held (`CONTRACT.md`, section 13). A first version that only looked at speed lost the third letter of `www` in a burst; core found that before it was used.
- **Next time:** test in the terminal the user really uses, and write down exactly where a result came from.

If the same mistake happens again, do not add a second entry. Improve the "Next time" line of the first one.

---

## 2026-12-29: pages looked off centre
- **Who:** screens
- **What happened:** the user saw settings and help sit left of the middle.
- **Cause:** pages were centred by the width planned for them, but the text filled only part of it. The tests checked the size of the picture, not where the text was in it.
- **Fix:** every part of a page is centred by the width it really draws (`addCentred`), and a test measures the empty space on both sides at widths 30 to 220.
- **Next time:** for anything about position, measure the finished picture.

## 2026-12-29: two copies saving at the same moment could lose a best or a setting
- **Who:** system
- **What happened:** both copies read the file, then both wrote it, so the first change was gone. It was known, and seen again as soon as a test with two processes ran without a lock.
- **Cause:** rereading before a save makes the gap small but does not close it.
- **Fix:** a lock from the operating system on `slyde.lock` around reading, changing and writing.
- **Next time:** test shared files with two real processes. Check after every save, not only at the end: the next save writes the lost value again and hides the loss.

## 2026-12-28: a save threw away changes made by someone else
- **Who:** system
- **What happened:** with two copies open, or after an edit by hand, the next change of any setting wrote all settings and undid the others' changes. Entries in `bests.json` that made no sense vanished at the next save, without a copy. Found by looking through the package for ways to lose data.
- **Cause:** a save wrote everything from memory, as if nobody else could touch the file. `bests.json` was reread before saving, `settings.json` was not.
- **Fix:** `SaveOptions` rereads the file and writes only what this copy changed. `bests.json` is copied to `.bad` before entries are dropped.
- **Next time:** before a save, ask what is in the file now and what of it would be lost. Compare with what was last loaded or saved, not with what is in the file.

## 2026-12-28: small promises on screen were not kept
- **Who:** lead
- **What happened:** in the real program, "press any key to focus" ignored keys, the message about wrong settings came back at every start, and messages were cut in narrow windows or covered the palette's edge.
- **Cause:** the tests checked that each message appears, not what the user does next, and only in wide windows.
- **Fix:** keys and clicks give focus, repaired settings are saved once, and messages are at most 30 characters and lie under the palette.
- **Next time:** for every message, test how it goes away, and at 30 columns.

## 2026-12-28: locked settings could be replaced with the defaults
- **Who:** system
- **What happened:** when `settings.json` was locked for a moment at launch, slyde used the defaults. The next save then wrote those over the user's good settings. Found while testing the real app.
- **Cause:** "can't be read" was treated like "has nothing useful in it", and settings were read only once, although `bests.json` was tried again.
- **Fix:** reading is tried again. If it still fails, `SaveOptions` never writes the file in that run. `ErrBadValues` tells the app when saving repaired settings is safe. The same goes for damaged settings or bests that could not be renamed to `.bad`.
- **Next time:** before writing a file, ask whether its old contents were really read. If not, leave it alone. Test with a file that is really locked, not only a missing or damaged one.

## 2026-12-28: a killed slyde left temp files behind for ever
- **Who:** system
- **What happened:** a kill in the middle of a save leaves `settings.json.<number>.tmp` in the settings folder, and nothing ever removed it. The lead found it in review.
- **Cause:** the cleanup ran only when a save failed. A killed program runs no cleanup.
- **Fix:** `Open` removes such files, but only ordinary files with exactly our name pattern that are over an hour old.
- **Next time:** whenever code makes a temporary file, decide who removes it after a kill. When deleting by pattern, write the near misses as tests first.

## 2026-12-28: a late answer moved the chosen button on the results page
- **Who:** screens, with the lead
- **What happened:** when another copy had saved a better best, the results page was built again to correct the text. The chosen button went back to the first, so Enter could start a new test instead of a repeat.
- **Cause:** the page had no way to receive a corrected best, so replacing the whole page was the only choice.
- **Fix:** the page accepts a `BestChecked` message and changes only that text.
- **Next time:** when something on an open page can change later, give the page a message for it. Never rebuild a page the user may already be using.

## 2026-12-28: the user's own text could become a personal best
- **Who:** lead
- **What happened:** picking the time limit that was already set forgot the user's text, but left it on screen. Finishing it saved a false best.
- **Cause:** a new test only started when a setting changed, and the results asked "is there a text now?" instead of "what kind of test was this?".
- **Fix:** leaving the text always starts a new test, and results use the finished test's own mode.
- **Next time:** test "set it to the value it already has", and decide from the finished thing, not from today's settings.

## 2026-12-28: the second of two shifted symbols was lost
- **Who:** lead
- **What happened:** `""` typed quickly gave one quote in terminals that report key releases.
- **Cause:** the press can arrive with Code `"` and the release with Code `'`, so the key looked held forever.
- **Fix:** a release forgets `Code` and `ShiftedCode`, and a release that fits nothing forgets every held key.
- **Next time:** never assume a press and its release carry the same code.

## 2026-12-28: failures in the background were not logged
- **Who:** lead
- **What happened:** a save failing during quit, and a crash inside a Bubble Tea command, left no useful log line.
- **Cause:** both reported to the update loop, which had stopped or never saw them.
- **Fix:** the saver logs its own failures, and `guard.go` turns a crash in a command into a message.
- **Next time:** log an error where it happens when its reader may be gone.

## 2026-12-28: the typing screen was only measured with English
- **Who:** typing
- **What happened:** the review found that Russian text took 7.3 ms per key (the limit is 2 ms), and that some letters made a row one cell too short.
- **Cause:** `lipgloss.Width` was called for every non-English letter on every frame. The check for letters that join their neighbour was skipped beside plain English letters, but Hindi and Thai signs join those too. A few signs join the letter after them.
- **Fix:** measure each character once and remember it. A test now draws every Unicode character beside others, and there are Russian and Chinese benchmarks.
- **Next time:** test and time text screens with more than English from the start. For a rule about characters, try all of them; it takes seconds.

## 2026-12-28: small windows and long values hid things the user needs
- **Who:** screens
- **What happened:** the review found that the palette did not show a number's range in windows of 6 to 10 rows, and that long character counts were cut off on the results page.
- **Cause:** the size tests only checked that nothing panicked and that the picture had the right size, not that the text was still there. Test data used short values.
- **Fix:** the range and the reason take lines from the list when the window is short, and the counts column grows.
- **Next time:** for each thing the contract says must be shown, search for it in the picture at the smallest size the app allows and with the longest real value. It happened again with the personal best and invalid lines at 30 columns: compare whole lines, for every possible text. It happened a third time with the number rows of the results page: check every line of a page, not only the one that was reported.

## 2026-12-28: escape codes from an environment variable reached the screen
- **Who:** screens
- **What happened:** the help page drew `SLYDE_HOME` as it was, with any escape codes in it.
- **Cause:** only pasted text and file names were treated as text from outside.
- **Fix:** paths go through `clean` before they are drawn.
- **Next time:** names, paths and environment variables all come from outside. Clean them where they are drawn.

## 2026-12-28: saving replaced a linked settings file with a plain one
- **Who:** system
- **What happened:** with `settings.json` as a symbolic link into a dotfiles folder, the first save removed the link. The lead found it in review.
- **Cause:** saving renames a temp file over the old one, and a rename replaces the link itself, not the file it leads to.
- **Fix:** find the real file first, and put the temp file next to it. The same goes for renaming a damaged file.
- **Next time:** whenever a file is replaced or renamed, test it as a symbolic link too: relative, chained, missing target and in a circle.

## 2026-12-28: a sound test passed or failed by luck
- **Who:** system
- **What happened:** the clipping test passed on Windows and then failed on Linux with silence.
- **Cause:** it looped over a map of volumes and then used whichever volume came last. Go visits maps in random order, so that was sometimes 0.
- **Fix:** set the volume again after the loop.
- **Next time:** use a list when anything after the loop depends on its order, and run new tests a few times with `-count=5`.

## 2026-12-28: `go test -race` does not build on the user's machine
- **Who:** system
- **What happened:** `cc1.exe: sorry, unimplemented: 64-bit mode not compiled in`.
- **Cause:** the race detector needs a C compiler, and the one installed (`C:\MinGW`) is 32-bit only.
- **Fix:** ran the race tests in the user's Kali WSL, which has gcc, with a temporary copy of Go for Linux.
- **Next time:** run race tests in WSL or leave them to CI. A 64-bit gcc on Windows would also fix it.

## 2026-12-28: settings tests ran for minutes because huh styles were rebuilt on every draw
- **Who:** screens
- **What happened:** the first test run passed two minutes and was stopped. One key on the settings page took 5 to 9 ms.
- **Cause:** huh calls the theme function many times for every key and field, and ours built the whole style set each time.
- **Fix:** build the styles once per theme and return the same pointer. A key now takes about 1 ms.
- **Next time:** a function given to `huh.ThemeFunc` must be cheap. Write the benchmark together with the screen, and run new tests with a short `-timeout`.

## 2026-12-28: "flag redefined: update" when using teatest
- **Who:** screens
- **What happened:** the test program panicked at start after teatest was imported.
- **Cause:** teatest brings in a package that already registers an `-update` flag, and our saved-picture tests registered one too.
- **Fix:** ours is called `-pictures`: `go test ./internal/ui/screens -pictures`.
- **Next time:** do not name a test flag `update` in a package that uses teatest.

## 2026-12-28: the typing tests ran for over two minutes
- **Who:** typing
- **What happened:** the first full test run did not finish in 2 minutes, and a frame took 0.4 ms or more at 200x50.
- **Cause:** the options test drew and measured the whole screen after every key, for every option value and size. `Frame` also wrote empty cells one at a time.
- **Fix:** draw once per value and size, run the big tests in parallel, and write the empty end of a row in one go. A frame now takes 0.12 to 0.25 ms, depending on how busy the machine is.
- **Next time:** count how many pictures a nested loop draws before running it, and run benchmarks early.

## 2026-12-28: a fuzz test stopped testing but still passed
- **Who:** core
- **What happened:** `FuzzClean` showed 0 runs per second for its last 18 seconds and still said PASS.
- **Cause:** Go was busy shrinking inputs, not trying new ones.
- **Fix:** ran it again with `-fuzzminimizetime=1x`: 478,389 runs, no failure.
- **Next time:** use that flag and read the run counts, not only PASS.

## 2026-12-28: the sound test was silent, and was reported as working
- **Who:** lead
- **What happened:** the user heard no clicks while typing. The lead had taken "no errors" as proof that sound worked.
- **Cause:** the test kept its Oto player in a local variable, so Go's garbage collector closed it soon after start. Oto reports no error for this.
- **Fix:** keep the context and player in long-lived fields. Measured on the Windows sound meter: no sound before, normal clicks after.
- **Next time:** measure real output, or ask the user, before saying that sound works.

## 2026-12-28: piped text made the program hang on quit (Windows)
- **Who:** lead
- **What happened:** `'text' | program.exe` read keys fine, but never exited. Stacks showed Bubble Tea closing `CONIN$` while a console read was still blocked on it.
- **Cause:** Bubble Tea 2.4.1 only uses its cancellable Windows reader when the console is `os.Stdin`. With a pipe it falls back to a reader that cannot be cancelled.
- **Fix:** make the console stdin again before starting Bubble Tea (`CONTRACT.md`, section 13). Tested: exits cleanly.
- **Next time:** always test quitting, not only starting, and test it with piped input too.

## 2026-12-28: curl is blocked in this environment
- **Who:** lead
- **What happened:** `curl` commands to look up library versions returned a "blocked" message.
- **Cause:** the context-mode plugin on this machine stops `curl` and `wget` in the shell.
- **Fix:** fetched through the plugin's `ctx_execute` tool with a small script.
- **Next time:** go straight to `ctx_execute`. Go module downloads (`go get`) work as normal.
