// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package options

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestSpecsMatchStruct(t *testing.T) {
	typ := reflect.TypeFor[Options]()
	var fields, ids []string
	for i := range typ.NumField() {
		fields = append(fields, typ.Field(i).Tag.Get("json"))
	}
	for _, s := range Specs() {
		ids = append(ids, s.ID)
	}
	slices.Sort(fields)
	slices.Sort(ids)
	if !slices.Equal(fields, ids) {
		t.Fatalf("struct and specs differ\nstruct %v\nspecs  %v", fields, ids)
	}
}

// Every listed value must be accepted and read back, and must land in the field with that JSON name.
func TestSetGetRoundTrip(t *testing.T) {
	for _, s := range Specs() {
		values := []string{"on", "off"}
		if s.Kind != KindToggle {
			values = nil
			for _, c := range s.Choices {
				values = append(values, c.Value)
			}
		}
		if len(values) == 0 || s.Title == "" || s.Help == "" || s.Group == "" {
			t.Errorf("%s: incomplete spec", s.ID)
		}
		for _, v := range values {
			o := Default()
			if err := o.Set(s.ID, v); err != nil {
				t.Errorf("%s=%s: %v", s.ID, v, err)
			}
			if got := o.Get(s.ID); got != v {
				t.Errorf("%s: set %s, got %s", s.ID, v, got)
			}
			b, _ := json.Marshal(o)
			var m map[string]any
			_ = json.Unmarshal(b, &m)
			want := map[string]any{"on": true, "off": false}[v]
			if s.Kind == KindToggle && m[s.ID] != want {
				t.Errorf("%s: JSON holds %v", s.ID, m[s.ID])
			}
			if s.Kind == KindChoice && m[s.ID] != v {
				t.Errorf("%s: JSON holds %v", s.ID, m[s.ID])
			}
		}
	}
}

func TestSetRejects(t *testing.T) {
	for _, c := range [][2]string{
		{"time", ""}, {"time", "9"}, {"time", "3601"}, {"time", "-30"}, {"time", "+30"}, {"time", " 30"},
		{"time", "30.5"}, {"time", "3e1"}, {"time", "٣٠"}, {"time", "000030"}, {"time", "99999999999999999999"},
		{"words", "9"}, {"words", "5001"}, {"lines", "6"}, {"volume", "101"},
		{"mode", "zen"}, {"mode", ""}, {"blind", "true"}, {"nope", "1"},
	} {
		o := Default()
		if err := o.Set(c[0], c[1]); err == nil {
			t.Errorf("%s=%q was accepted", c[0], c[1])
		}
		if o != Default() {
			t.Errorf("%s=%q changed the options", c[0], c[1])
		}
	}
	o := Default()
	if err := o.Set("time", "00045"); err != nil || o.Time != 45 {
		t.Errorf("leading zeros: %v %d", err, o.Time)
	}
}

func TestNormalized(t *testing.T) {
	if o, bad := Default().Normalized(); len(bad) != 0 || o != Default() {
		t.Errorf("defaults are not valid: %v", bad)
	}
	o := Default()
	o.Mode, o.Time, o.Volume, o.Blind = "zen", -5, 1<<40, true
	fixed, bad := o.Normalized()
	want := Default()
	want.Blind = true
	if fixed != want || !slices.Equal(bad, []string{"mode", "time", "volume"}) {
		t.Errorf("got %+v, bad %v", fixed, bad)
	}
}

func TestLooks(t *testing.T) {
	o := Default()
	o.Volume = 70
	for _, stop := range []string{"off", "letter", "word"} {
		o.StopOnError = stop // the user's choice, which a look must not change
		want := o
		want.LineMode, want.Highlight = "tape_letter", "word"
		s := SingleLineLook(o)
		if s != want {
			t.Errorf("single line look: %+v", s)
		}
		if DefaultLook(s) != o {
			t.Errorf("default look did not restore the options, stop on error %s", stop)
		}
	}
}
