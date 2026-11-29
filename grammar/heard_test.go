package grammar

import (
	"strings"
	"testing"
)

func TestHeard(t *testing.T) {
	for in, want := range map[string]string{
		// An accent's sounds, before what they stand for.
		"reckless taxi":                    "request taxi",
		"red west pushback":                "request pushback",
		"reguas descent":                   "request descent",
		"oscar kilo vilco":                 "oscar kilo wilco",
		"adding two seven zero":            "heading two seven zero",
		"this sent three thousand feet":    "descend three thousand feet",
		"squawk for tree two one":          "squawk four tree two one",
		"one one eight the table one zero": "one one eight decimal one zero",
		// Left as said elsewhere.
		"regular":                 "regular",
		"adding fuel":             "adding fuel",
		"we walk to the stand":    "we walk to the stand",
		"right turn":              "right turn",
		"this is the end of it":   "this is the end of it",
		"we made a left turn":     "we made a left turn",
		"made a made a":           "mayday mayday",
		"request runway two four": "request runway two four",
		// A pilot's own correction: the last word wins.
		"heading two seven zero correction two eight zero":                          "heading two eight zero",
		"climb flight level three five zero correction three six zero":              "climb flight level three six zero",
		"turn left heading two seven zero correction turn right heading two":        "turn right heading two",
		"speedbird one two three correction speedbird one two four":                 "speedbird one two four",
		"squawk four three two one correction":                                      "squawk four three two one",
		"correction two eight zero":                                                 "two eight zero",
		"heading two seven zero correction two eight zero correction two nine zero": "heading two nine zero",
	} {
		if got := strings.Join(Heard(Words(in)), " "); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

// The app's crew and radio calls go through Find: an accent reaches them.
func TestFindHeard(t *testing.T) {
	cmds := []Command{
		{Intent: "request_taxi", Phrases: []string{"request taxi"}},
		{Intent: "request_pushback", Phrases: []string{"request pushback"}},
		{Intent: "request_descent", Phrases: []string{"request descent"}},
		{Intent: "wilco", Phrases: []string{"wilco"}},
		{Intent: "flaps", Phrases: []string{"flaps one", "flaps two"}},
	}
	for text, want := range map[string]string{
		"Ground, OK-ABC, reckless taxi.":          "request_taxi",
		"Oscar kilo red west pushback":            "request_pushback",
		"Speedbird one two three regular descent": "request_descent",
		"Vilco.":                           "wilco",
		"flaps two, correction, flaps one": "flaps",
		"regular":                          "",
	} {
		got, ok := Find(cmds, text)
		if got != want || ok != (want != "") {
			t.Errorf("%q: got %q %v, want %q", text, got, ok, want)
		}
	}
}

func TestHeardLiveRun2(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"walk four three two one", "squawk four three two one"},
		{"taxi via alpha free den bravo", "taxi via alpha three then bravo"},
		{"request feedback", "request pushback"},
		{"kilo echo november alpha gulf", "kilo echo november alpha golf"},
		{"calls onboard one four seven", "souls on board one four seven"},
		{"falls on board", "souls on board"},
		{"request turn to zero degrees", "request turn two zero degrees"},
		{"reduce speed to five zero knots", "reduce speed two five zero knots"},
		{"reduce speed to two five zero knots", "reduce speed to two five zero knots"},
		{"one two one decimal liner", "one two one decimal niner"},
		// Left alone outside their context.
		{"we walk to the stand", "we walk to the stand"},
		{"feedback on the approach", "feedback on the approach"},
		{"free of traffic", "free of traffic"},
	} {
		if got := strings.Join(Heard(strings.Fields(c.in)), " "); got != c.want {
			t.Errorf("Heard(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
