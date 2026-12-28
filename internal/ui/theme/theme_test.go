package theme

import (
	"reflect"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

func TestIconsAreOneCell(t *testing.T) {
	for _, set := range []string{"unicode", "nerd"} {
		v := reflect.ValueOf(New(set, true).Icons)
		for i := range v.NumField() {
			if w := lipgloss.Width(v.Field(i).String()); w != 1 {
				t.Errorf("%s %s is %d cells wide", set, v.Type().Field(i).Name, w)
			}
		}
	}
}

func TestHit(t *testing.T) {
	z := []ui.Zone{{X: 0, Y: 0, W: 10, H: 3, Action: ui.Action{ID: "under"}}, {X: 2, Y: 1, W: 2, H: 1, Action: ui.Action{ID: "over"}}}
	for _, c := range []struct {
		x, y int
		id   string
		ok   bool
	}{{2, 1, "over", true}, {4, 1, "under", true}, {9, 2, "under", true}, {10, 0, "", false}, {0, 3, "", false}, {-1, 0, "", false}} {
		if a, ok := ui.Hit(z, c.x, c.y); a.ID != c.id || ok != c.ok {
			t.Errorf("Hit(%d,%d) = %v %v", c.x, c.y, a, ok)
		}
	}
}
