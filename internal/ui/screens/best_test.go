// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
)

// A late answer must give the same picture as a page made with the right answer from the start,
// with the same button chosen. That proves nothing else changed.
func TestBestCheckedChangesOnlyTheBest(t *testing.T) {
	own := sampleData()
	own.TextName = "notes.txt"
	for name, d := range map[string]ResultData{"normal": sampleData(), "own text": own} {
		buttons := len(NewResults(d, testTheme()).(*results).buttons())
		for chosen := range buttons {
			for _, size := range append(sizes, [2]int{30, 6}, [2]int{30, 8}, [2]int{60, 30}) {
				for _, c := range []struct {
					msg  BestChecked
					want string
				}{
					{BestChecked{false, 130}, "personal best 130"},
					{BestChecked{true, 88}, "new personal best, was 88"},
					{BestChecked{true, 0}, "new personal best"},
					{BestChecked{false, 0}, ""},
				} {
					at := fmt.Sprintf("%s, button %d, %v, %+v", name, chosen, size, c.msg)
					page := func(d ResultData) Screen {
						s := NewResults(d, testTheme())
						s.SetSize(size[0], size[1])
						for range chosen {
							keys(s, "right")
						}
						return s
					}
					s := page(d)
					s.Frame() // the user has already seen the page
					a, _ := s.Update(c.msg)
					wantActions(t, a)

					right := d
					right.IsBest, right.BestWPM = c.msg.IsBest, c.msg.BestWPM
					fresh := page(right)
					f := s.Frame()
					checkFrame(t, f, size[0], size[1])
					if f.Content != fresh.Frame().Content {
						t.Errorf("%s: differs from a page made with the right answer", at)
					}
					text := ansi.Strip(f.Content)
					if !strings.Contains(text, c.want) || c.want == "" && strings.Contains(text, "personal best") {
						t.Errorf("%s: want %q in\n%s", at, c.want, text)
					}
					wantActions(t, keys(s, "enter"), s.(*results).buttons()[chosen].action)
				}
			}
		}
	}
}

func TestBestCheckedNeverMakesAnInvalidTestABest(t *testing.T) {
	for _, validity := range []engine.Validity{engine.TooShort, engine.AFK, engine.LowAccuracy} {
		for _, size := range append(sizes, [2]int{30, 6}) {
			d := sampleData()
			d.Result.Validity, d.IsBest, d.BestWPM = validity, false, 0
			s := NewResults(d, testTheme())
			s.SetSize(size[0], size[1])
			before := s.Frame().Content
			s.Update(BestChecked{IsBest: true, BestWPM: 50})
			after := s.Frame().Content
			if after != before || strings.Contains(ansi.Strip(after), "personal best") {
				t.Errorf("validity %d, %v: the page changed", validity, size)
			}
		}
	}
}
