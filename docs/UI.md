# Screens and colours

The feel we want: calm, lots of empty space, and nothing on screen that is not useful right now.
Everything is centred. No boxes around the words. Only the palette has a border.

## Colours

Only the terminal's own colours, so slyde matches any colour scheme.

| Style | Colour | Used for |
|---|---|---|
| `Text` | default text colour | words already typed right |
| `Sub` | bright black | words not typed yet, labels, hints |
| `Main` | cyan | highlight, numbers, selected options |
| `Accent` | yellow | personal best, key names |
| `Error` | red | wrong letters |
| `ErrorExtra` | red, faint | extra letters |
| `Key` | bright black | a resting key on the keymap |
| `KeyDown` | cyan, reversed | a lit key |
| `KeyWrong` | red, reversed | a lit key that was wrong |

- Never set a background colour, apart from reversed keys. The terminal's own background shows through.
- The cursor keeps the terminal's cursor colour.
- Without colour support, wrong letters are underlined and the selected item is bold, so nothing depends on colour alone.
- **Colourful mode:** letters typed right use `Main` instead of `Text`.
- **Flipped colours:** swap `Text` and `Sub`, so the words ahead are bright and typed ones are dim.

## Typing screen, before you start

```
  slyde                                                        settings  help

            @ punctuation  # numbers  |  time  words  |  15  30  60  120  custom


                              english   stop on letter
          long few home very seem if good all down when because the
          people under work never same another while they last here
          each will school may help line set after move right study


                      q  w  e  r  t  y  u  i  o  p  [  ]
                       a  s  d  f  g  h  j  k  l  ;  '
                        z  x  c  v  b  n  m  ,  .  /
                              ───────────────

                    enter restart     esc command palette
```

## While typing

The header, mode bar and hints disappear and leave empty space. Nothing else moves.
The counter replaces the status line: seconds left, or `4/10` in words mode.

```
          23
          long few home very seem if good all down when because the
          people under work never same another while they last here
          each will school may help line set after move right study
```

## Single moving line

```
                                     4/10
                                     |play work during on change hand
```

The caret stays in the middle and the text moves past it. Both ends dim.

## Results

```
  wpm          120 |         ..--''''--..
  101           80 | ''--..''            ''--..
  acc           40 |
  100%           0 |____________________________
                     1    2    3    4    5    6

  test type        raw     characters    consistency    time
  words 10         101     50/0/0/0      87%            6s
  english
  stop on letter

                   new personal best, was 97

              next test     repeat     settings
```

- WPM and accuracy are drawn as large three-row digits when the window is at least 80 x 24. Otherwise they are plain text.
- The WPM line uses `Main`, raw uses `Sub`, and errors are red marks.
- An invalid test replaces the best line with the reason, in red.

## Command palette

```
                 ╭──────────────────────────────────────────╮
                 │ > caret                                  │
                 │                                          │
                 │ caret style                         bar  │
                 │ caret blink                          on  │
                 ╰──────────────────────────────────────────╯
```

- 60 columns wide, or the window width minus 4. At most 10 rows of results.
- The current value is on the right in `Sub`. The selected row uses `Main`.

## Mouse

The mode bar, header links, palette rows and result buttons can be clicked. Every click has a keyboard way to do the same.
While slyde is open, most terminals let you select text by holding Shift.

## Icons

- `unicode` uses only common symbols that ordinary fonts contain.
- `nerd` uses Nerd Font icons. WezTerm includes these. They are never on by default, because other terminals may show empty boxes.
- An icon always sits next to a word. It never stands alone.
