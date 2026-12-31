// Package crew is the shared set of commands a pilot gives the other crew
// member (a copilot, or an autopilot standing in for one): hand over and
// take back control, go around, autopilot on and off, a heading, an
// altitude, and the light-aircraft wording beside it ("fly it for me",
// "take us home").
//
// Every audio source ends as text — whisper on the PC microphone, a tablet's
// audio recognised on the PC, SAPI with SRGS, a typed line — and Parse is the
// one deterministic function from that text to an intent with typed values,
// so every application hears the same words the same way. What an intent
// does is the application's.
//
// The phrases are tables per language (Lang); English ("en") is the only one
// shipped. Parse is English.
package crew

import (
	"strconv"
	"strings"

	"github.com/mrlm-net/voice-goio/grammar"
)

// The intents, Result.Intent and the SRGS out.intent.
const (
	// The pilot takes the controls: "my controls", "I have control", "hand back".
	IntentMyControls = "my_controls"
	// The other crew member flies: "your controls", "you have control",
	// "take over", "fly it for me".
	IntentYourControls = "your_controls"
	IntentGoAround     = "go_around"
	IntentAutopilotOn  = "autopilot_on"
	IntentAutopilotOff = "autopilot_off"
	// A heading: Result.Heading, Result.Turn.
	IntentHeading = "heading"
	// An altitude or flight level: Result.AltitudeFt, Result.FL, Result.Vertical.
	IntentAltitude = "altitude"
	// Stop the climb or descent; an altitude said with it is carried
	// ("level off at five thousand").
	IntentLevelOff     = "level_off"
	IntentTakeUsHome   = "take_us_home"
	IntentFollowRoute  = "follow_route"
	IntentNextWaypoint = "next_waypoint"
)

// Turn and Vertical values.
const (
	TurnLeft  = "left"
	TurnRight = "right"

	VerticalClimb   = "climb"
	VerticalDescend = "descend"
)

// Result is a command heard, with every value said in the same breath.
type Result struct {
	// Intent is one of the Intent constants. A fixed phrase wins over a
	// value ("go around, heading two seven zero" is go_around with Heading
	// 270); of a heading and an altitude, the one said first.
	Intent string
	// Heading is 1–360 degrees, 0 not said.
	Heading int
	// Turn is TurnLeft or TurnRight when said ("turn left heading …"), else "".
	Turn string
	// AltitudeFt is feet, a multiple of 100; FL*100 for a flight level; 0 not said.
	AltitudeFt int
	// FL is the flight level when said as one ("flight level one two zero"
	// is 120), else 0.
	FL int
	// Vertical is VerticalClimb or VerticalDescend when said, else "".
	Vertical string
}

// Tags are the result as recognition tags, the same names Lang.SRGS sets:
// intent, heading, turn, altitude, fl, vertical (empty values left out).
func (r Result) Tags() map[string]string {
	m := map[string]string{"intent": r.Intent}
	put := func(k string, v int) {
		if v != 0 {
			m[k] = strconv.Itoa(v)
		}
	}
	put("heading", r.Heading)
	put("altitude", r.AltitudeFt)
	put("fl", r.FL)
	if r.Turn != "" {
		m["turn"] = r.Turn
	}
	if r.Vertical != "" {
		m["vertical"] = r.Vertical
	}
	return m
}

// Parse is the English command in text (For("en").Parse).
func Parse(text string) (Result, bool) { return english.Parse(text) }

// Commands are the English fixed phrases (For("en").Commands).
func Commands() []grammar.Command { return english.Commands() }

// SRGS is the English grammar for SAPI (For("en").SRGS).
func SRGS() (string, error) { return english.SRGS() }

// SRGSWith is the English grammar merged with an application's own
// commands (For("en").SRGSWith).
func SRGSWith(extra []grammar.Command) (string, error) { return english.SRGSWith(extra) }

// Languages are the language tags shipped, "en" first.
func Languages() []string {
	out := make([]string, 0, len(langs))
	for _, l := range langs {
		out = append(out, l.tag)
	}
	return out
}

// For is the table of a language tag: "en", "en-US" and "en_GB" are "en".
// ok false for a language not shipped.
func For(tag string) (*Lang, bool) {
	base := strings.ToLower(tag)
	if i := strings.IndexAny(base, "-_"); i >= 0 {
		base = base[:i]
	}
	for _, l := range langs {
		if l.tag == base {
			return l, true
		}
	}
	return nil, false
}

// langs are the shipped tables, the default first. A language is one file
// (en.go) with its table, listed here.
var langs = []*Lang{english}

// Tag is the language tag, "en".
func (l *Lang) Tag() string { return l.tag }

// Commands are the fixed phrases (no values) for grammar.Match and
// grammar.Find, a copy.
func (l *Lang) Commands() []grammar.Command {
	out := make([]grammar.Command, len(l.fixed))
	for i, c := range l.fixed {
		out[i] = grammar.Command{Intent: c.Intent, Phrases: append([]string(nil), c.Phrases...)}
	}
	return out
}

// Parse is the command said in text, from any recogniser or typed: case,
// punctuation and numerals do not matter ("Turn left, heading 270." is
// "turn left heading two seven zero"). The fixed phrases match as
// grammar.Find does (anywhere, a long word slightly misheard, a one-word
// phrase only alone); a heading or an altitude needs its number right after
// its word, and a value that cannot be is not taken. ok false: no command.
func (l *Lang) Parse(text string) (Result, bool) {
	toks := l.tokens(text)
	if len(toks) == 0 {
		return Result{}, false
	}
	if l.heard != nil {
		toks = l.heard(toks)
	}
	var r Result
	hAt, aAt := -1, -1
	if h, at, ok := l.findHeading(toks); ok {
		r.Heading, r.Turn, hAt = h.Heading, h.Turn, at
	}
	if a, at, ok := l.findAltitude(toks); ok {
		r.AltitudeFt, r.FL, r.Vertical, aAt = a.AltitudeFt, a.FL, a.Vertical, at
	}
	if intent, ok := grammar.Find(l.fixed, strings.Join(toks, " ")); ok {
		r.Intent = intent
		return r, true
	}
	switch {
	case hAt >= 0 && (aAt < 0 || hAt < aAt):
		r.Intent = IntentHeading
	case aAt >= 0:
		r.Intent = IntentAltitude
	default:
		return Result{}, false
	}
	return r, true
}
