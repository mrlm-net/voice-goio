package crew

import (
	"regexp"
	"strings"

	"github.com/mrlm-net/voice-goio/grammar"
)

// Lang is one language's table: the fixed phrases, the words around a
// heading and an altitude, and its number words. The matching (Parse) and
// the SRGS (SRGS) are the same code for every language; a language is data.
type Lang struct {
	tag     string // "en"
	xmlLang string // the SRGS xml:lang, "en-US"

	// fixed are the phrases without a value.
	fixed []grammar.Command
	// heard rewrites the words as a human hears them (accents, a pilot's
	// correction); nil none. English: grammar.Heard.
	heard func([]string) []string

	// A heading: [turn] [left|right] heading N, or turn left|right N.
	headingWords []string
	turnWords    []string
	left, right  []string
	// relative are words after a number that make a turn relative ("turn
	// left thirty degrees"), not a heading, when no heading word was said.
	relative []string

	// An altitude: a trigger, up to maxFill filler words, then flight level
	// N or a number of feet.
	climb, descend, altitude [][]string
	fillers                  []string
	flightLevel              [][]string
	feet                     []string

	// Numbers: digit words ("niner" too), cardinal words, multipliers.
	digits   map[string]int
	spelt    [10]string // a numeral's digits as said, for the tokens
	ones     map[string]int
	teens    map[string]int
	tens     map[string]int
	hundred  []string
	thousand []string
	and      []string
}

const maxFill = 3

// thousandsSep is a number written with a thousands separator: "15,000".
var thousandsSep = regexp.MustCompile(`(\d),(\d{3})\b`)

// flWritten is a flight level written as whisper does: "FL120", "FL 120".
var flWritten = regexp.MustCompile(`(?i)\bfl\s?(\d{2,3})\b`)

// tokens are the words of text as said: lower case, punctuation dropped,
// numerals spelt digit by digit in the language ("270" is two seven zero,
// "5,000" five zero zero zero, "FL120" flight level one two zero, "5000ft"
// five zero zero zero ft).
func (l *Lang) tokens(text string) []string {
	text = strings.ReplaceAll(text, "’", "'")
	text = thousandsSep.ReplaceAllString(text, "${1}${2}")
	if len(l.flightLevel) > 0 {
		text = flWritten.ReplaceAllString(text, strings.Join(l.flightLevel[0], " ")+" ${1}")
	}
	var out []string
	for _, w := range grammar.Words(text) {
		w = strings.Trim(w, "'")
		// Runs of digits and of letters apart: "5000ft", "a320".
		start := 0
		for i := 1; i <= len(w); i++ {
			if i < len(w) && isDigit(w[i]) == isDigit(w[start]) {
				continue
			}
			part := w[start:i]
			start = i
			if isDigit(part[0]) {
				for _, d := range part {
					out = append(out, l.spelt[d-'0'])
				}
			} else if part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// at reports the phrase at the start of toks, and its length.
func at(toks []string, phrase []string) bool {
	if len(toks) < len(phrase) {
		return false
	}
	for i, w := range phrase {
		if toks[i] != w {
			return false
		}
	}
	return true
}

func anyAt(toks []string, phrases [][]string) int {
	for _, p := range phrases {
		if at(toks, p) {
			return len(p)
		}
	}
	return 0
}

func in(w string, set []string) bool {
	for _, s := range set {
		if s == w {
			return true
		}
	}
	return false
}

// number reads a number at the start of toks: digit by digit ("two seven
// zero", "five zero zero zero"), in thousands and hundreds ("five
// thousand", "three thousand five hundred", "one zero thousand", "thirty
// five hundred"), as cardinals ("ninety", "two hundred seventy") or a digit
// and tens ("two seventy"). n is the words taken, run the digits said one by
// one (0 when said otherwise).
func (l *Lang) number(toks []string) (v, n, run int) {
	if len(toks) == 0 {
		return 0, 0, 0
	}
	for n < len(toks) {
		d, ok := l.digits[toks[n]]
		if !ok {
			break
		}
		v = v*10 + d
		n++
	}
	run = n
	if n == 0 {
		v, n = l.small(toks)
		if n == 0 {
			return 0, 0, 0
		}
	} else if n == 1 && v > 0 {
		// "two seventy": hundreds and tens.
		if s, k := l.small(toks[1:]); k > 0 && s >= 10 {
			return v*100 + s, 1 + k, 0
		}
	}
	rest := toks[n:]
	switch {
	case len(rest) > 0 && in(rest[0], l.thousand):
		v *= 1000
		n++
		run = 0
		// "… five hundred" after the thousands.
		if h, k := l.single(toks[n:]); k > 0 && len(toks) > n+k && in(toks[n+k], l.hundred) {
			v += h * 100
			n += k + 1
		}
	case len(rest) > 0 && in(rest[0], l.hundred):
		v *= 100
		n++
		run = 0
		// "two hundred (and) seventy".
		k := 0
		if len(toks) > n && in(toks[n], l.and) {
			k = 1
		}
		if s, j := l.small(toks[n+k:]); j > 0 {
			v += s
			n += k + j
		}
	}
	return v, n, run
}

// single is one digit, a digit word or a cardinal 1–9.
func (l *Lang) single(toks []string) (int, int) {
	if len(toks) == 0 {
		return 0, 0
	}
	if d, ok := l.digits[toks[0]]; ok && d > 0 {
		return d, 1
	}
	if d, ok := l.ones[toks[0]]; ok {
		return d, 1
	}
	return 0, 0
}

// small is a cardinal 1–99: "seven", "fifteen", "ninety", "seventy five".
func (l *Lang) small(toks []string) (int, int) {
	if len(toks) == 0 {
		return 0, 0
	}
	if v, ok := l.teens[toks[0]]; ok {
		return v, 1
	}
	if v, ok := l.tens[toks[0]]; ok {
		if len(toks) > 1 {
			if o, ok := l.ones[toks[1]]; ok {
				return v + o, 2
			}
		}
		return v, 1
	}
	if v, ok := l.ones[toks[0]]; ok {
		return v, 1
	}
	return 0, 0
}

type heading struct {
	Heading int
	Turn    string
}

// findHeading is the first heading said: [turn] [left|right] heading N, or
// turn left|right N (not "N degrees", a relative turn). The heading is
// 1–360, said in at most three digits.
func (l *Lang) findHeading(toks []string) (heading, int, bool) {
	for i := 0; i < len(toks); i++ {
		side := func(w string) string {
			switch {
			case in(w, l.left):
				return TurnLeft
			case in(w, l.right):
				return TurnRight
			}
			return ""
		}
		var h heading
		start := i
		j := i
		if in(toks[j], l.turnWords) {
			j++
		}
		if j < len(toks) {
			if s := side(toks[j]); s != "" {
				h.Turn = s
				j++
			}
		}
		word := j < len(toks) && in(toks[j], l.headingWords)
		if word {
			j++
		} else if !(in(toks[i], l.turnWords) && h.Turn != "") {
			continue
		}
		v, n, run := l.number(toks[j:])
		if n == 0 || run > 3 || v < 1 || v > 360 {
			continue
		}
		if !word && j+n < len(toks) && in(toks[j+n], l.relative) {
			continue
		}
		h.Heading = v
		return h, start, true
	}
	return heading{}, -1, false
}

type altitude struct {
	AltitudeFt, FL int
	Vertical       string
}

// findAltitude is the first altitude said: a trigger (climb, descend,
// altitude, maintain, level off), up to three fillers ("to", "and
// maintain"), then flight level N (10–600) or feet (100–60000, a multiple
// of 100). "flight level N" alone is an altitude too.
func (l *Lang) findAltitude(toks []string) (altitude, int, bool) {
	for i := 0; i < len(toks); i++ {
		var a altitude
		j := i
		switch {
		case anyAt(toks[i:], l.climb) > 0:
			a.Vertical = VerticalClimb
			j += anyAt(toks[i:], l.climb)
		case anyAt(toks[i:], l.descend) > 0:
			a.Vertical = VerticalDescend
			j += anyAt(toks[i:], l.descend)
		case anyAt(toks[i:], l.altitude) > 0:
			j += anyAt(toks[i:], l.altitude)
		case anyAt(toks[i:], l.flightLevel) > 0:
			// "flight level one two zero" with no trigger: read below.
		default:
			continue
		}
		for k := 0; k < maxFill && j < len(toks) && in(toks[j], l.fillers); k++ {
			j++
		}
		if n := anyAt(toks[j:], l.flightLevel); n > 0 {
			v, k, run := l.number(toks[j+n:])
			if k == 0 || (run != 0 && (run < 2 || run > 3)) || v < 10 || v > 600 {
				continue
			}
			a.FL, a.AltitudeFt = v, v*100
			return a, i, true
		}
		if j == i {
			continue
		}
		v, k, _ := l.number(toks[j:])
		if k == 0 || v < 100 || v > 60000 || v%100 != 0 {
			continue
		}
		a.AltitudeFt = v
		return a, i, true
	}
	return altitude{}, -1, false
}
