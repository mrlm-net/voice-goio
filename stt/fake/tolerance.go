package fake

import "strings"

// Small deviations real pilots make, and a recogniser's near misses, are
// accepted; realism comes first. A word is mapped only to the one word it can
// be, and a callsign is matched loosely only in its airline word: the flight
// number, a value and a choice between two aircraft are never guessed, so a
// doubtful transmission stays say_again, as a controller would answer it.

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
	// "squawk" heard as "to walk", before the code.
	{[]string{"to", "walk"}, "squawk", isDigitWord},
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
}

// nearRequest: "request" as an accent says it ("reguas", "rekvest"), a word
// of r and at most three letters off, before what is requested.
func nearRequest(w string) bool {
	return len(w) >= 4 && w[0] == 'r' && w != "right" && w != "runway" && editDistance(w, "request") <= 3
}

func isDigitWord(w string) bool { _, ok := digitWord[w]; return ok }

func isDigitOrLetter(w string) bool { return digitOrLetter(w) }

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

// alikePairs are two words said or heard for others.
var alikePairs = map[[2]string]string{
	{"stand", "by"}:           "standby",
	{"stand", "bye"}:          "standby",
	{"will", "co"}:            "wilco",
	{"i", "dent"}:             "ident",
	{"request", "descend"}:    "request descent",
	{"requesting", "descend"}: "requesting descent",
}

// tolerate rewrites the tokens to the phraseology's words.
func tolerate(toks []string) []string {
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
			_, prevDigit := digitWord[out[len(out)-1]]
			_, nextDigit := digitWord[toks[i+1]]
			if nextDigit && (prevDigit || out[len(out)-1] == "squawk") {
				out = append(out, "four")
				continue
			}
		}
		// "via bravo an alpha": and, between two taxiway letters only.
		if toks[i] == "an" && len(out) > 0 && i+1 < len(toks) {
			_, prevLetter := letterWord[out[len(out)-1]]
			_, nextLetter := letterWord[toks[i+1]]
			if prevLetter && nextLetter {
				out = append(out, "and")
				continue
			}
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

// heardBefore matches a heardAs entry at the start of toks, with the word
// after it what the entry needs; n is how many tokens it took, 0 none.
func heardBefore(toks []string) (string, int) {
	for _, h := range heardAs {
		n := len(h.words)
		if len(toks) <= n || !equal(toks[:n], h.words) || !h.next(toks[n]) {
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
		if len(toks) <= n || !equal(toks[:n], h.words) || !h.prev(prev) || !h.next(toks[n]) {
			continue
		}
		return h.want, n
	}
	return "", 0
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

// matchCallsignLoose finds a callsign whose airline word is close to the
// one said ("lafansa four echo kilo" for Lufthansa four echo kilo) with
// every other word exact. Only when one aircraft on frequency matches.
func (p *Parser) matchCallsignLoose(toks []string) (string, []string) {
	var found string
	var at, n int
	for spoken, icao := range p.roster {
		words := strings.Fields(spoken)
		if len(words) < 2 || digitOrLetter(words[0]) {
			continue
		}
		// A short airline word ("csa") only with the name after it said
		// right ("lines"), one or two letters off: "usa lines", "esn lines"
		// for CSA Lines.
		short := len(words[0]) < 4
		if short && (len(words) < 3 || digitOrLetter(words[1])) {
			continue
		}
		for start := 0; start < len(toks); start++ {
			// The airline word in one token, or heard as two ("speed bird").
			for split := 1; split <= 2; split++ {
				end := start + split + len(words) - 1
				if end > len(toks) {
					continue
				}
				airline := strings.Join(toks[start:start+split], "")
				near := nearWord(airline, words[0])
				// The end of a compound airline word heard right after a garbled
				// start: "in bird" for Speedbird.
				if !short && split == 2 && len(toks[start+1]) >= 4 && strings.HasSuffix(words[0], toks[start+1]) {
					near = true
				}
				if short {
					near = split == 1 && len(airline) == len(words[0]) && editDistance(airline, words[0]) <= 2
				}
				if !near || !equal(toks[start+split:end], words[1:]) {
					continue
				}
				if found != "" && found != icao {
					return "", toks // two aircraft: not guessed
				}
				if found == "" || end-start > n {
					found, at, n = icao, start, end-start
				}
			}
		}
	}
	if found == "" {
		return "", toks
	}
	rest := make([]string, 0, len(toks)-n)
	rest = append(rest, toks[:at]...)
	rest = append(rest, toks[at+n:]...)
	return found, rest
}

func digitOrLetter(w string) bool {
	_, d := digitWord[w]
	_, l := letterWord[w]
	return d || l
}

func equal(a, b []string) bool {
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

// nearWord reports a word heard near enough to the airline word: a third of its
// letters may differ (lufthansa/lafansa 3 of 9), but never the first letter.
func nearWord(heard, want string) bool {
	if heard == want {
		return true
	}
	if heard == "" || heard[0] != want[0] {
		return false
	}
	return editDistance(heard, want) <= len(want)/3
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
