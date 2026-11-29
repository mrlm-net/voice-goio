package fake

import (
	"strconv"
	"strings"
)

// The approach and en-route side of the controller grammar (APP, DIR, ACC):
// levels, headings, direct to a fix, speeds, the approach clearance, the
// squawk and "report established". The equivalent of the "radar" rule in
// controller.grxml. The values are read by the pilot grammar's own parsers
// (level, digits, runway), so a level ends in zero and "27L" is two seven
// left on both sides of the radio.
//
// A controller chains instructions ("turn left heading two four zero,
// descend four thousand feet, cleared ILS approach runway two four, report
// established"). The intent is the first of them in radarOrder, and the
// others come back as tags (radarSecondary): nothing said is thrown away.
//
// Realism first: an instruction said with a value that cannot be (a level
// not ending in zero, a squawk with an eight, a heading of four five zero)
// makes the whole transmission say_again, as a pilot answers it; the other
// instructions are not acted on half heard.

// radarFound is one instruction read from the transmission.
type radarFound struct {
	intent, value string
	tags          map[string]string
}

// radarRule reads one kind of instruction: ok, found; unclear, said with a
// value that cannot be.
type radarRule func(toks []string) (f radarFound, ok, unclear bool)

// radarOrder is the priority of the intent: the approach clearance first,
// then the level, the heading, direct, the speed, the squawk, ident and the
// report.
var radarOrder = []radarRule{approachRule, levelRule, headingRule, directRule, speedRule, squawkRule, identRule, reportRule}

// radarSecondary is the tag an instruction's value goes in when another
// instruction of the same transmission is the intent.
var radarSecondary = map[string]string{
	"descend": "level", "climb": "level", "heading": "heading", "direct": "direct",
	"speed": "speed", "squawk": "squawk", "report": "report",
}

// radar is the approach and en-route instruction in toks; tags gets the
// further tags. unclear: an instruction was said with a value that cannot
// be, and the transmission is say_again.
func radar(toks []string, tags map[string]string) (intent, value string, unclear bool) {
	var found []radarFound
	for _, rule := range radarOrder {
		f, ok, bad := rule(toks)
		if bad {
			return "", "", true
		}
		if ok {
			found = append(found, f)
		}
	}
	if len(found) == 0 {
		return "", "", false
	}
	for i, f := range found {
		for k, v := range f.tags {
			tags[k] = v
		}
		if i == 0 {
			continue
		}
		switch k := radarSecondary[f.intent]; {
		case f.intent == "ident":
			tags["ident"] = "true"
		case k != "" && f.value != "":
			tags[k] = f.value
		}
	}
	if i, ok := any(toks, "qnh", "altimeter"); ok {
		if q, _ := digits(toks, i); len(q) == 4 {
			tags["qnh"] = q
		}
	}
	return found[0].intent, found[0].value, false
}

// approachTypes are the approaches named in an approach clearance, as
// tagged in approach_type.
var approachTypes = map[string]string{
	"ils": "ils", "localizer": "localizer", "localiser": "localizer", "rnav": "rnav", "rnp": "rnp",
	"visual": "visual", "vor": "vor", "ndb": "ndb", "gls": "gls",
}

// approachRule: "cleared ILS approach runway two four", "cleared for the
// RNAV approach runway zero six", "cleared visual approach runway 27L".
// Not "cleared to land" or "for take-off" (the tower's), nor "cleared to
// Prague": an approach word follows "cleared (for the)".
func approachRule(toks []string) (radarFound, bool, bool) {
	for i, t := range toks {
		if t != "cleared" && t != "clear" {
			continue
		}
		j := skipWord(toks, skipWord(toks, i+1, "for"), "the")
		// "cleared straight in ILS": a word between, never more.
		for k := j; k < len(toks) && k <= j+1; k++ {
			typ, named := approachTypes[toks[k]]
			if !named && toks[k] != "approach" {
				continue
			}
			f := radarFound{intent: "approach", tags: map[string]string{}}
			if named {
				f.tags["approach_type"] = typ
			}
			if r, ok := phrase(toks[k:], "runway"); ok {
				f.value = runway(toks[k:], r)
			}
			return f, true, false
		}
	}
	return radarFound{}, false, false
}

// levelRule: "descend flight level eight zero", "climb and maintain five
// thousand feet", "when ready descend to altitude three thousand",
// "expedite descent flight level one two zero". A level is the pilot
// grammar's (level): it ends in zero.
func levelRule(toks []string) (radarFound, bool, bool) {
	at, intent := -1, ""
	for i, t := range toks {
		switch t {
		case "descend", "descent":
			at, intent = i+1, "descend"
		case "climb":
			at, intent = i+1, "climb"
		}
		if at >= 0 {
			break
		}
	}
	if at < 0 {
		return radarFound{}, false, false
	}
	f := radarFound{intent: intent, tags: map[string]string{}}
	if has(toks, "expedite") {
		f.tags["expedite"] = "true"
	}
	if has(toks, "when ready") {
		f.tags["when_ready"] = "true"
	}
	for at < len(toks) && levelFiller[toks[at]] {
		at++
	}
	v, _ := level(toks, at)
	if v == "" {
		// "descend" with no level heard: the level is what it carries.
		return radarFound{}, false, true
	}
	f.value = v
	return f, true, false
}

// levelFiller are the words between climb or descend and the level.
var levelFiller = map[string]bool{"to": true, "and": true, "maintain": true, "altitude": true,
	"when": true, "ready": true, "now": true, "expedite": true}

// headingRule: "turn left heading two seven zero" (turn: left), "fly
// heading zero niner zero", "continue present heading" (present: true).
// "runway heading" is not a heading said.
func headingRule(toks []string) (radarFound, bool, bool) {
	if has(toks, "present heading") {
		return radarFound{intent: "heading", tags: map[string]string{"present": "true"}}, true, false
	}
	for i, t := range toks {
		if t != "heading" || i > 0 && toks[i-1] == "runway" {
			continue
		}
		v, _ := digits(toks, i+1)
		n, err := strconv.Atoi(v)
		if len(v) != 3 || err != nil || n < 1 || n > 360 {
			return radarFound{}, false, true
		}
		f := radarFound{intent: "heading", value: v, tags: map[string]string{}}
		if i > 0 && (toks[i-1] == "left" || toks[i-1] == "right") {
			f.tags["turn"] = toks[i-1]
		}
		return f, true, false
	}
	return radarFound{}, false, false
}

// directRule: "proceed direct kilo echo november alpha golf" (spelled, as
// the pilot grammar's request_direct) or "direct to OKLUK" (the fix as one
// word, three to five letters, as whisper writes a name): the fix upper
// case.
func directRule(toks []string) (radarFound, bool, bool) {
	i, ok := phrase(toks, "direct")
	if !ok {
		return radarFound{}, false, false
	}
	i = skipWord(toks, i, "to")
	if v, _ := letters(toks, i); len(v) >= 3 {
		return radarFound{intent: "direct", value: v}, true, false
	}
	if i < len(toks) && fixWord(toks[i]) {
		return radarFound{intent: "direct", value: strings.ToUpper(toks[i])}, true, false
	}
	return radarFound{}, false, false
}

// notFix are the short words said after "direct" that name no fix.
var notFix = map[string]bool{"the": true, "to": true, "and": true, "then": true, "final": true, "when": true,
	"ready": true, "now": true, "for": true, "via": true, "point": true, "fix": true, "own": true, "your": true}

func fixWord(w string) bool {
	if len(w) < 3 || len(w) > 5 || notFix[w] || digitOrLetter(w) {
		return false
	}
	for i := 0; i < len(w); i++ {
		if w[i] < 'a' || w[i] > 'z' {
			return false
		}
	}
	return true
}

// speedRule: "reduce speed two two zero knots" (adjust: reduce), "increase
// speed to two five zero", "maintain two five zero knots", "speed one eight
// zero knots", "no speed restriction" and "resume normal speed"
// (restriction: none). A speed is three digits ending in zero: speeds are
// assigned in steps of ten knots (PANS-ATM 4.6.1).
func speedRule(toks []string) (radarFound, bool, bool) {
	if has(toks, "no speed restriction", "no speed restrictions", "no speed limit", "resume normal speed", "normal speed") {
		return radarFound{intent: "speed", tags: map[string]string{"restriction": "none"}}, true, false
	}
	for i, t := range toks {
		adjust := ""
		j := i + 1
		switch t {
		case "reduce", "increase", "maintain":
			adjust = t
			j = skipWord(toks, j, "speed")
		case "speed":
			if i > 0 && (toks[i-1] == "reduce" || toks[i-1] == "increase" || toks[i-1] == "maintain") {
				continue // read at the word before
			}
		default:
			continue
		}
		j = skipWord(toks, j, "to")
		v, k := digits(toks, j)
		knots := k < len(toks) && (toks[k] == "knots" || toks[k] == "knot")
		if v == "" || t == "maintain" && j == i+1 && !knots {
			// "maintain" a level, or nothing said after it.
			continue
		}
		if len(v) != 3 || !strings.HasSuffix(v, "0") || v[0] == '0' {
			return radarFound{}, false, true
		}
		f := radarFound{intent: "speed", value: v, tags: map[string]string{}}
		if adjust != "" {
			f.tags["adjust"] = adjust
		}
		return f, true, false
	}
	return radarFound{}, false, false
}

// squawkRule: "squawk four three two one": a transponder code, four octal
// digits; one with an eight or a nine is misheard.
func squawkRule(toks []string) (radarFound, bool, bool) {
	i, ok := phrase(toks, "squawk")
	if !ok {
		return radarFound{}, false, false
	}
	v, _ := digits(toks, i)
	if v == "" {
		return radarFound{}, false, false // "squawk ident" is identRule's
	}
	if len(v) != 4 || strings.ContainsAny(v, "89") {
		return radarFound{}, false, true
	}
	return radarFound{intent: "squawk", value: v}, true, false
}

// identRule: "squawk ident", "ident".
func identRule(toks []string) (radarFound, bool, bool) {
	if has(toks, "ident") {
		return radarFound{intent: "ident"}, true, false
	}
	return radarFound{}, false, false
}

// reportRule: "report established", "report when established", "report
// localizer established": value established.
func reportRule(toks []string) (radarFound, bool, bool) {
	i, ok := phrase(toks, "report")
	if !ok {
		return radarFound{}, false, false
	}
	for k := i; k < len(toks) && k <= i+2; k++ {
		if toks[k] == "established" {
			return radarFound{intent: "report", value: "established"}, true, false
		}
	}
	return radarFound{}, false, false
}
