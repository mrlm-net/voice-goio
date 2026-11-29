package grammar

import "strings"

// Heard rewrites the words of a transmission to the phraseology's words, as
// a human controller or crew member would understand them however the
// recogniser spelled them: an accent's sounds ("adding two seven zero" is
// heading, "reckless climb" request climb, "vilco" wilco), words heard apart
// or together ("this sent" descend, "stand by" standby), and a pilot's own
// correction ("heading two seven zero, correction, two eight zero" keeps
// two eight zero).
//
// Realism first: a word is rewritten only where it can mean one thing, most
// only before (or between) what they stand for, so the same word elsewhere is
// left as said. Values are never guessed.
//
// Words are lower case, as Words gives them; numbers as words
// (whisper.Spoken).
func Heard(words []string) []string {
	var in []string
	for _, w := range words {
		if s, ok := split[w]; ok {
			in = append(in, s...)
			continue
		}
		in = append(in, w)
	}
	return corrected(heard(in))
}

// alike maps a word to the phraseology word it is said or heard as.
var alike = map[string]string{
	"iden": "ident", "eiden": "ident", "idon": "ident", "idoned": "ident", "idents": "ident",
	"approve": "approved", "soles": "souls",
	"requests": "request",
	"wilko":    "wilco", "willco": "wilco",
	"squak":       "squawk",
	"affirmative": "affirm",
	"centre":      "center",
	"nier":        "niner",
	// A w said as v (Czech, German, Polish…).
	"vilco": "wilco", "vilko": "wilco",
	"establish": "established",
}

// heardAs are words that stand for a phraseology word only before what
// follows it in a call; elsewhere they are left as they are.
var heardAs = []struct {
	words []string // as heard
	want  string   // the phraseology word(s)
	next  func(string) bool
}{
	// "heading" with a silent h: "adding two seven zero".
	{[]string{"adding"}, "heading", isDigitWord},
	{[]string{"eading"}, "heading", isDigitWord},
	// "request" said with an accent ("rekvest"), before what is requested.
	{[]string{"reckless"}, "request", requested},
	{[]string{"rekvest"}, "request", requested},
	{[]string{"rekwest"}, "request", requested},
	{[]string{"regular"}, "request", requested},
	{[]string{"rex"}, "request", requested},
	{[]string{"red", "west"}, "request", requested},
	{[]string{"red", "was"}, "request", requested},
	{[]string{"wreck", "west"}, "request", requested},
	// "descend" or "descent" heard apart, before the level.
	{[]string{"this", "sent"}, "descend", leveled},
	{[]string{"this", "send"}, "descend", leveled},
	{[]string{"this", "end"}, "descent", leveled},
	{[]string{"dissent"}, "descent", leveled},
	{[]string{"resent"}, "descent", leveled},
	// "niner" with an l, among the digits of a callsign or a value.
	{[]string{"liner"}, "niner", isDigitOrLetter},
	// "souls on board" heard as "source on board".
	{[]string{"source"}, "souls", func(w string) bool { return w == "on" }},
	// "squawk" heard as "to walk" or "walk", before the code.
	{[]string{"to", "walk"}, "squawk", isDigitWord},
	{[]string{"walk"}, "squawk", isDigitWord},
	// th said as f or d (Czech, German…): "free" three, "den" then.
	{[]string{"free"}, "three", isDigitWord},
	{[]string{"den"}, "then", isDigitOrLetter},
	{[]string{"calls"}, "souls", func(w string) bool { return w == "on" }},
	{[]string{"falls"}, "souls", func(w string) bool { return w == "on" }},
	{[]string{"toes"}, "souls", func(w string) bool { return w == "on" }},
}

// heardBetween are words that stand for a phraseology word only between
// what comes before and after it.
var heardBetween = []struct {
	words      []string
	want       string
	prev, next func(string) bool
}{
	// "decimal" heard as "the table", inside a frequency.
	{[]string{"the", "table"}, "decimal", isDigitWord, isDigitWord},
	// "two" heard as "to" in "deviation two zero degrees".
	{[]string{"to"}, "two", func(w string) bool { return w == "deviation" }, isDigitWord},
	// "three" said "free" after a taxiway letter or a digit: "alpha free".
	{[]string{"free"}, "three", isDigitOrLetter, nil},
	// "golf" heard as "gulf", spelling a name or a waypoint.
	{[]string{"gulf"}, "golf", isDigitOrLetter, nil},
	// "niner" heard as "liner" at the end of a frequency: "decimal liner".
	{[]string{"liner"}, "niner", func(w string) bool { return w == "decimal" || isDigitWord(w) }, nil},
	// "pushback" heard as "feedback", requested.
	{[]string{"feedback"}, "pushback", func(w string) bool { return w == "request" || w == "requesting" }, nil},
}

// split are words heard as one that are two.
var split = map[string][]string{"onboard": {"on", "board"}}

// alikePairs are two words said or heard for others.
var alikePairs = map[[2]string]string{
	{"stand", "by"}:           "standby",
	{"stand", "bye"}:          "standby",
	{"will", "co"}:            "wilco",
	{"i", "dent"}:             "ident",
	{"request", "descend"}:    "request descent",
	{"requesting", "descend"}: "requesting descent",
}

var digitWords = map[string]bool{
	"zero": true, "oh": true, "one": true, "two": true, "three": true, "tree": true, "four": true,
	"fower": true, "five": true, "fife": true, "six": true, "seven": true, "eight": true, "nine": true,
	"niner": true,
}

var letterWords = map[string]bool{
	"alpha": true, "bravo": true, "charlie": true, "delta": true, "echo": true, "foxtrot": true,
	"golf": true, "hotel": true, "india": true, "juliett": true, "juliet": true, "kilo": true,
	"lima": true, "mike": true, "november": true, "oscar": true, "papa": true, "quebec": true,
	"romeo": true, "sierra": true, "tango": true, "uniform": true, "victor": true, "whiskey": true,
	"xray": true, "yankee": true, "zulu": true,
}

func isDigitWord(w string) bool { return digitWords[w] }

func isDigitOrLetter(w string) bool { return digitWords[w] || letterWords[w] }

// requested: what a pilot requests, the word after "request".
func requested(w string) bool {
	switch w {
	case "climb", "descent", "descend", "direct", "pushback", "push", "taxi", "startup", "start",
		"deviation", "turn", "higher", "lower", "level", "vectors", "landing", "takeoff", "departure",
		"immediate", "return", "frequency", "change", "heading", "speed", "lineup", "line":
		return true
	}
	return false
}

// leveled: what follows descend in a level instruction.
func leveled(w string) bool { return w == "to" || w == "flight" || isDigitWord(w) }

// nearRequest: "request" as an accent says it ("reguas", "rekvest"), a word
// of r and at most three letters off, before what is requested.
func nearRequest(w string) bool {
	return len(w) >= 4 && w[0] == 'r' && w != "right" && w != "runway" && editDistance(w, "request") <= 3
}

func heard(toks []string) []string {
	out := toks[:0:0]
	for i := 0; i < len(toks); i++ {
		// "made a, made a, made a" is how a recogniser hears mayday; said
		// twice at least, never a single "made a" ("we made a turn").
		if n := repeats(toks[i:], "made", "a"); n >= 2 {
			for range n {
				out = append(out, "mayday")
			}
			i += 2*n - 1
			continue
		}
		if i+1 < len(toks) {
			if w, ok := alikePairs[[2]string{toks[i], toks[i+1]}]; ok {
				out = append(out, strings.Fields(w)...)
				i++
				continue
			}
		}
		// "squawk for tree two one": four, in a run of digits only.
		if toks[i] == "for" && len(out) > 0 && i+1 < len(toks) {
			prev := out[len(out)-1]
			if isDigitWord(toks[i+1]) && (isDigitWord(prev) || prev == "squawk") {
				out = append(out, "four")
				continue
			}
		}
		// "via bravo an alpha": and, between two taxiway letters only.
		if toks[i] == "an" && len(out) > 0 && i+1 < len(toks) && letterWords[out[len(out)-1]] && letterWords[toks[i+1]] {
			out = append(out, "and")
			continue
		}
		// "speed to five zero": two, when the speed has only two digits left.
		if toks[i] == "to" && len(out) > 0 && out[len(out)-1] == "speed" && digitRun(toks[i+1:]) == 2 {
			out = append(out, "two")
			continue
		}
		// "request turn to zero degrees": two, before the degrees.
		if toks[i] == "to" && len(out) > 0 && out[len(out)-1] == "turn" && i+1 < len(toks) && isDigitWord(toks[i+1]) && degreesWithin(toks[i+1:], 4) {
			out = append(out, "two")
			continue
		}
		if w, n := heardBefore(toks[i:]); n > 0 {
			out = append(out, w)
			i += n - 1
			continue
		}
		if len(out) > 0 {
			if w, n := heardIn(out[len(out)-1], toks[i:]); n > 0 {
				out = append(out, w)
				i += n - 1
				continue
			}
		}
		if i+1 < len(toks) && toks[i] != "request" && nearRequest(toks[i]) && requested(toks[i+1]) {
			out = append(out, "request")
			continue
		}
		if w, ok := alike[toks[i]]; ok {
			out = append(out, w)
			continue
		}
		out = append(out, toks[i])
	}
	return out
}

// corrected applies a pilot's own correction, the last one said: what
// follows "correction" replaces what it corrects. A number corrects the
// number just before ("heading two seven zero correction two eight zero"
// is heading two eight zero); words correct from where the same word was
// said ("turn left correction turn right heading" is turn right heading).
// With nothing to correct, only the word goes.
func corrected(toks []string) []string {
	for {
		c := -1
		for i, w := range toks {
			if w == "correction" {
				c = i
				break
			}
		}
		if c < 0 {
			return toks
		}
		before, after := toks[:c], toks[c+1:]
		var keep []string
		switch {
		case len(after) == 0:
			keep = before
		case isDigitWord(after[0]):
			// The run of digits before is what is corrected.
			j := len(before)
			for j > 0 && isDigitWord(before[j-1]) {
				j--
			}
			keep = before[:j]
		default:
			// From the last time the first corrected word was said.
			j := len(before)
			for k := len(before) - 1; k >= 0; k-- {
				if before[k] == after[0] {
					j = k
					break
				}
			}
			keep = before[:j]
		}
		toks = append(keep[:len(keep):len(keep)], after...)
	}
}

// heardBefore matches a heardAs entry at the start of toks, with the word
// after it what the entry needs; n is how many tokens it took, 0 none.
func heardBefore(toks []string) (string, int) {
	for _, h := range heardAs {
		n := len(h.words)
		if len(toks) <= n || !equalWords(toks[:n], h.words) || !h.next(toks[n]) {
			continue
		}
		return h.want, n
	}
	return "", 0
}

// heardIn matches a heardBetween entry at the start of toks, after prev.
func heardIn(prev string, toks []string) (string, int) {
	for _, h := range heardBetween {
		n := len(h.words)
		if len(toks) < n || !equalWords(toks[:n], h.words) || !h.prev(prev) {
			continue
		}
		if h.next != nil && (len(toks) == n || !h.next(toks[n])) {
			continue
		}
		return h.want, n
	}
	return "", 0
}

// digitRun is how many digit words toks starts with.
func digitRun(toks []string) int {
	n := 0
	for n < len(toks) && isDigitWord(toks[n]) {
		n++
	}
	return n
}

// degreesWithin reports "degrees" among the first n words.
func degreesWithin(toks []string, n int) bool {
	for i := 0; i < len(toks) && i < n; i++ {
		if toks[i] == "degrees" || toks[i] == "degree" {
			return true
		}
	}
	return false
}

// repeats counts how many times the pair starts toks over.
func repeats(toks []string, a, b string) int {
	n := 0
	for len(toks) >= 2 && toks[0] == a && toks[1] == b {
		n++
		toks = toks[2:]
	}
	return n
}

func equalWords(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
