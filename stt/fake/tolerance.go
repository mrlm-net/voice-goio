package fake

import (
	"strings"

	"github.com/mrlm-net/voice-goio/grammar"
)

// Small deviations real pilots make, and a recogniser's near misses, are
// accepted; realism comes first. A word is mapped only to the one word it can
// be, and a callsign is matched loosely only in its airline word: the flight
// number, a value and a choice between two aircraft are never guessed, so a
// doubtful transmission stays say_again, as a controller would answer it.

// tolerate rewrites the tokens to the phraseology's words (grammar.Heard,
// shared with grammar.Find).
func tolerate(toks []string) []string { return grammar.Heard(toks) }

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
