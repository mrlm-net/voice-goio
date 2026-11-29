// Package fake provides the non Windows speech recognition backends: a parser
// over spoken ATC text, a stdin driven recogniser for development, and a script
// driven one for regression runs.
//
// The parser is a hand written equivalent of grammar/atc.grxml. Having the same
// phrases tagged the same way by two independent implementations is what lets
// one corpus (testdata/stt/*.jsonl) validate both the Windows SAPI backend and
// everything that runs on the development machine.
package fake

import (
	"strconv"
	"strings"

	voicegoio "github.com/mrlm-net/voice-goio"
	"github.com/mrlm-net/voice-goio/normalise"
)

// Parser turns spoken pilot text into semantic tags. Callsign resolution is
// restricted to the aircraft on frequency, mirroring the dynamic rule the SAPI
// grammar rebuilds on every roster change.
type Parser struct {
	// spoken form (lower case) -> ICAO identifier
	roster map[string]string
	// controller: the controller side (grammar.Controller), not the pilot's
	controller bool
	// expect: the readbacks the controller waits for (Expect)
	expect []map[string]string
}

// NewParser returns a parser with an empty roster.
func NewParser() *Parser { return &Parser{roster: map[string]string{}} }

// SetCallsigns replaces the roster. Every phraseology variant of a callsign is
// registered, so "Speedbird one two three" and "Speedbird one two tree" both
// resolve to BAW123.
//
// The identifier itself is registered too — "CSA1234", and "OKABC" for a
// registration written with a hyphen. Speech never produces those, so it makes
// no difference to the Windows backend, but this parser also backs the typing
// harness, and being made to type "CSA one two three four" to refer to an
// aircraft the screen is calling CSA1234 is a papercut with nothing behind it.
func (p *Parser) SetCallsigns(cs []voicegoio.Callsign) {
	r := make(map[string]string, len(cs)*3)
	for _, c := range cs {
		icao := strings.ToUpper(c.ICAO)
		spoken := c.Spoken
		if spoken == "" {
			spoken = normalise.SpokenCallsign(c.ICAO)
		}
		for _, v := range normalise.SpokenVariants(spoken) {
			r[strings.ToLower(v)] = icao
		}
		r[strings.ToLower(icao)] = icao
		if bare := strings.ReplaceAll(strings.ToLower(icao), "-", ""); bare != "" {
			r[bare] = icao
		}
	}
	p.roster = r
}

// digitWord maps every spoken digit, in both phraseologies, to its character.
var digitWord = map[string]byte{
	"zero": '0', "oh": '0', "one": '1', "two": '2',
	"three": '3', "tree": '3', "four": '4', "fower": '4',
	"five": '5', "fife": '5', "six": '6', "seven": '7',
	"eight": '8', "nine": '9', "niner": '9',
}

var letterWord = map[string]byte{
	"alpha": 'A', "bravo": 'B', "charlie": 'C', "delta": 'D', "echo": 'E',
	"foxtrot": 'F', "golf": 'G', "hotel": 'H', "india": 'I', "juliett": 'J',
	"juliet": 'J', "kilo": 'K', "lima": 'L', "mike": 'M', "november": 'N',
	"oscar": 'O', "papa": 'P', "quebec": 'Q', "romeo": 'R', "sierra": 'S',
	"tango": 'T', "uniform": 'U', "victor": 'V', "whiskey": 'W', "xray": 'X',
	"yankee": 'Y', "zulu": 'Z',
}

// Parse returns the recognition for one spoken transmission.
//
// Confidence is synthetic here: 0.95 when a known callsign and a known intent
// were both found, 0.6 when only one of the two was, and 0 for anything the
// grammar would have rejected. The application applies the same threshold it
// applies to the real engine, so the two backends behave alike.
func (p *Parser) Parse(text string) voicegoio.Recognition {
	if p.controller {
		return p.parseController(text)
	}
	rec := p.parsePilot(text)
	if len(p.expect) > 0 {
		rec = p.expected(tokenize(text), rec)
	}
	return rec
}

func (p *Parser) parsePilot(text string) voicegoio.Recognition {
	toks := tokenize(text)
	rec := voicegoio.Recognition{Text: text, Tags: map[string]string{}}

	callsign, rest, loose := p.matchCallsign(toks)
	if callsign != "" {
		rec.Tags[voicegoio.TagCallsign] = callsign
	}
	intent, value := parseBody(rest)
	if intent == "" {
		// A transmission may put the callsign last: "descending flight level
		// one zero zero, Speedbird one two three".
		intent, value = parseBody(toks)
	}
	// "flight level" said with no level heard ("one two one zero zero"):
	// the level is what a controller acts on, so it is asked again, never
	// taken for a check-in. A distress call keeps its intent.
	if intent != "mayday" && intent != "pan_pan" && unclearLevel(toks) {
		intent = ""
	}
	// A turn of zero degrees is no turn: the number was misheard.
	if intent == "request_deviation" && strings.Trim(strings.TrimRight(value, "LR"), "0") == "" && strings.ContainsAny(value, "0") {
		intent = ""
	}
	if intent == "" {
		rec.Tags[voicegoio.TagIntent] = voicegoio.IntentSayAgain
		if callsign == "" {
			rec.Tags[voicegoio.TagReason] = voicegoio.ReasonNoCallsign
			return rec
		}
		// The aircraft was identified; only the phraseology was not. That is a
		// partial recognition, and reporting it as zero confidence with a
		// callsign attached is a contradiction.
		rec.Tags[voicegoio.TagReason] = voicegoio.ReasonOffGrammar
		rec.Confidence = 0.5
		return rec
	}
	rec.Tags[voicegoio.TagIntent] = intent
	if value != "" {
		rec.Tags[voicegoio.TagValue] = value
	}
	if intent == "readback_clearance" {
		clearanceDetail(toks, rec.Tags)
	}
	// "descent to flight level one zero zero, Q N H one zero one tree" is one
	// readback carrying two pieces of information. The intent is the descent;
	// the pressure would otherwise be thrown away.
	if intent != "readback_qnh" {
		if i, ok := any(toks, "qnh", "altimeter"); ok {
			if q, _ := digits(toks, i); len(q) == 4 {
				rec.Tags["qnh"] = q
			}
		}
	}
	switch {
	case callsign != "" && intent != voicegoio.IntentSayAgain && loose:
		rec.Confidence = 0.85
	case callsign != "" && intent != voicegoio.IntentSayAgain:
		rec.Confidence = 0.95
	case intent == "mayday" || intent == "pan_pan":
		// An aircraft in distress may not be on the roster at all — it may have
		// just switched to this frequency precisely because it is in trouble.
		// Report it confidently and let the controller ask who is calling.
		rec.Confidence = 0.9
	default:
		rec.Confidence = 0.6
	}
	return rec
}

func tokenize(s string) []string {
	s = strings.ToLower(s)
	s = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == ' ' || r == '-' {
			return r
		}
		return ' '
	}, s)
	return tolerate(strings.Fields(s))
}

// matchCallsign finds the longest roster entry anywhere in the transmission and
// returns the words around it.
//
// Anywhere, not just at the start or the end: a distress call puts the signal
// first and the callsign after it — "mayday mayday mayday, Speedbird one two
// three, engine failure" — and that is the one transmission that must not be
// missed.
//
// loose: no entry was said exactly, and one was matched by its airline
// word alone (matchCallsignLoose).
func (p *Parser) matchCallsign(toks []string) (icao string, rest []string, loose bool) {
	// Down to one token: a spoken callsign is always several words, but a
	// typed identifier is one.
	for n := min(len(toks), 8); n >= 1; n-- {
		for start := 0; start+n <= len(toks); start++ {
			icao, ok := p.roster[strings.Join(toks[start:start+n], " ")]
			if !ok {
				continue
			}
			rest := make([]string, 0, len(toks)-n)
			rest = append(rest, toks[:start]...)
			rest = append(rest, toks[start+n:]...)
			return icao, rest, false
		}
	}
	if icao, rest := p.matchCallsignLoose(toks); icao != "" {
		return icao, rest, true
	}
	return "", toks, false
}

// digits collects consecutive spoken digits starting at i.
//
// A token that is already written as digits is taken as it stands. The
// recogniser never produces one, but the typing harness does, and "15000" is a
// great deal easier to type than "one fife zero zero zero".
func digits(toks []string, i int) (string, int) {
	var b []byte
	for ; i < len(toks); i++ {
		if d, ok := digitWord[toks[i]]; ok {
			b = append(b, d)
			continue
		}
		if isNumeric(toks[i]) {
			b = append(b, toks[i]...)
			i++
			break
		}
		break
	}
	return string(b), i
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// letters collects consecutive NATO letters, with optional trailing digit, as
// used by taxiway identifiers (alpha three -> A3).
func letters(toks []string, i int) (string, int) {
	var b []byte
	for ; i < len(toks); i++ {
		if l, ok := letterWord[toks[i]]; ok {
			b = append(b, l)
			continue
		}
		if d, ok := digitWord[toks[i]]; ok && len(b) > 0 {
			b = append(b, d)
			continue
		}
		break
	}
	return string(b), i
}

// unclearLevel reports "flight level" with no level after it.
func unclearLevel(toks []string) bool {
	for i := 0; i+1 < len(toks); i++ {
		if toks[i] == "flight" && toks[i+1] == "level" {
			if v, _ := level(toks, i); v == "" {
				return true
			}
		}
	}
	return false
}

// level parses any of the ways an altitude is spoken:
// "flight level three five zero" -> FL350, "five thousand" -> 5000,
// "two thousand five hundred" -> 2500.
func level(toks []string, i int) (string, int) {
	// "FL370" as typed, alongside the spoken "flight level tree seven zero".
	if i < len(toks) && len(toks[i]) > 2 && strings.HasPrefix(toks[i], "fl") && isNumeric(toks[i][2:]) {
		return "FL" + toks[i][2:], i + 1
	}
	if i+1 < len(toks) && toks[i] == "flight" && toks[i+1] == "level" {
		d, j := digits(toks, i+2)
		// A level of more than three digits ("one two one zero zero") is
		// none: misheard, said again, never guessed.
		if d == "" || len(d) > 3 || !strings.HasSuffix(d, "0") {
			return "", i
		}
		return "FL" + d, j
	}
	d, j := digits(toks, i)
	if d == "" {
		return "", i
	}
	if j < len(toks) && toks[j] == "thousand" {
		v, _ := strconv.Atoi(d)
		total := v * 1000
		j++
		if d2, k := digits(toks, j); d2 != "" && k < len(toks) && toks[k] == "hundred" {
			h, _ := strconv.Atoi(d2)
			total += h * 100
			j = k + 1
		}
		return strconv.Itoa(total), j
	}
	if j < len(toks) && toks[j] == "hundred" {
		v, _ := strconv.Atoi(d)
		return strconv.Itoa(v * 100), j + 1
	}
	// Every level and altitude ends in zero (FL350, 5000): "three two one"
	// is a misheard code, not a level.
	if !strings.HasSuffix(d, "0") {
		return "", i
	}
	return d, j
}

// findLevel looks for a level anywhere in the transmission, for the case where
// it is not where the phrase that triggered the rule expects it.
func findLevel(toks []string) string {
	for i := range toks {
		if v, _ := level(toks, i); v != "" {
			return v
		}
	}
	return ""
}

// frequency parses "one two seven decimal four five" -> 127.45.
func frequency(toks []string, i int) (string, int) {
	whole, j := digits(toks, i)
	if len(whole) < 3 || j >= len(toks) {
		return "", i
	}
	if toks[j] != "decimal" && toks[j] != "point" {
		return "", i
	}
	frac, k := digits(toks, j+1)
	if frac == "" {
		return "", i
	}
	return whole + "." + frac, k
}

// phrase reports whether toks contains the given consecutive words, and where.
func phrase(toks []string, words ...string) (int, bool) {
	for i := 0; i+len(words) <= len(toks); i++ {
		ok := true
		for j, w := range words {
			if toks[i+j] != w {
				ok = false
				break
			}
		}
		if ok {
			return i + len(words), true
		}
	}
	return 0, false
}

func any(toks []string, words ...string) (int, bool) {
	for _, w := range words {
		if i, ok := phrase(toks, strings.Fields(w)...); ok {
			return i, true
		}
	}
	return 0, false
}

// parseBody is the equivalent of the "body" and "short" rules in atc.grxml.
// The order of the checks is the priority order: a transmission that contains
// both "say again" and something else is a say again.
func parseBody(toks []string) (intent, value string) {
	if len(toks) == 0 {
		return "", ""
	}
	// Distress and urgency outrank everything, including "say again": a
	// transmission that contains "mayday" is a mayday whatever else is in it,
	// and misclassifying one is the worst thing this parser can do.
	if _, ok := phrase(toks, "mayday"); ok {
		return "mayday", emergencyNature(toks)
	}
	if _, ok := phrase(toks, "pan", "pan"); ok {
		return "pan_pan", emergencyNature(toks)
	}
	// A go-around is reported, not read back, and it outranks the readback
	// rules for the same reason a mayday does: the aircraft is no longer doing
	// what the controller last told it to, and "going around, climb tree
	// thousand" must not be filed as an altitude readback.
	if _, ok := any(toks, "going around", "go around"); ok {
		return "report_going_around", ""
	}
	if _, ok := phrase(toks, "say", "again"); ok {
		return voicegoio.IntentSayAgain, ""
	}
	// "ident" and "squawk ident" are the same instruction; the squawk rule
	// below needs four digits and so declines this one on its own.
	if _, ok := phrase(toks, "ident"); ok {
		return "ident", ""
	}
	for _, w := range []string{"standby", "roger", "wilco", "affirm", "negative"} {
		if _, ok := phrase(toks, w); ok {
			return w, ""
		}
	}

	// A transmission that says "request" is a request even when it also
	// contains a word the readback rules match, such as "request climb".
	requested := has(toks, "request", "requesting", "we would like")
	if requested {
		if intent, value = parseRequest(toks); intent != "" {
			return intent, value
		}
	}

	// --- readbacks -----------------------------------------------------
	// A departure clearance readback, which SPEC.md 4.4 lists and which was
	// missing: "cleared to Amsterdam via buzad one golf departure, climb
	// flight level eight zero, squawk four tree two one". The squawk is the
	// value because it is the element a wrong readback most often turns on;
	// the SID and the level come back as secondary tags.
	if isClearanceReadback(toks) {
		if v, _ := digits(toks, indexAfter(toks, "squawk")); len(v) == 4 {
			return "readback_clearance", v
		}
		return "readback_clearance", ""
	}

	if i, ok := any(toks, "climbing to", "descending to", "descent to", "down to", "climbing", "descending",
		"climb to", "descend to", "maintaining", "maintain", "climb", "descend", "descent"); ok {
		if v, _ := level(toks, skipWord(toks, i, "to")); v != "" {
			return "readback_altitude", v
		}
	}
	if i, ok := any(toks, "turn left heading", "turn right heading", "fly heading", "heading"); ok {
		if v, _ := digits(toks, i); len(v) == 3 {
			return "readback_heading", v
		}
	}
	if i, ok := any(toks, "reduce speed", "increase speed", "maintain speed", "speed"); ok {
		if v, _ := digits(toks, i); v != "" {
			return "readback_speed", v
		}
	}
	if i, ok := any(toks, "contact", "monitoring", "over to", "going to"); ok {
		if v, j := frequency(toks, skipStation(toks, i)); v != "" {
			_ = j
			return "readback_frequency", v
		}
	}
	// A frequency read back on its own, with no "contact" in front of it, which
	// is how most pilots actually do it: "one one eight decimal five, Speedbird
	// one two three".
	if v, _ := frequency(toks, 0); v != "" {
		return "readback_frequency", v
	}
	if i, ok := any(toks, "squawking", "squawk"); ok {
		if v, _ := digits(toks, i); len(v) == 4 {
			return "readback_squawk", v
		}
	}
	if i, ok := any(toks, "qnh", "altimeter"); ok {
		if v, _ := digits(toks, i); len(v) == 4 {
			return "readback_qnh", v
		}
	}
	if _, ok := any(toks, "continue approach", "continuing approach", "continue"); ok {
		// "Continue approach" is an instruction in its own right. The runway
		// is optional and, when given, follows the word "runway" rather than
		// the phrase that matched.
		v := ""
		if j, found := any(toks, "runway"); found {
			v = runway(toks, j)
		}
		return "readback_continue", v
	}
	if i, ok := any(toks, "taxiing via", "taxi via", "via"); ok {
		if v := route(toks, i); v != "" {
			return "readback_taxi", v
		}
	}
	if i, ok := any(toks, "runway"); ok {
		if v := runway(toks, i); v != "" {
			return "readback_runway", v
		}
	}

	if !requested {
		if intent, value = parseRequest(toks); intent != "" {
			return intent, value
		}
	}

	if i, ok := any(toks, "souls on board", "persons on board", "pob"); ok {
		// The answer to the question every emergency ends with. The count is
		// the value; fuel is spoken in the same breath but is a separate unit
		// and is left in the text for the application to read if it wants it.
		if v, _ := digits(toks, i); v != "" {
			return "report_souls", v
		}
		return "report_souls", ""
	}

	// --- reports -------------------------------------------------------
	if _, ok := any(toks, "ready for departure", "ready for takeoff", "ready"); ok {
		return "report_ready", ""
	}
	if _, ok := any(toks, "established on the localizer", "localizer established", "established"); ok {
		return "report_established", ""
	}
	if _, ok := any(toks, "runway vacated", "vacated", "runway vacate", "clear of the runway"); ok {
		return "report_vacated", ""
	}
	if _, ok := any(toks, "field in sight", "runway in sight", "traffic in sight"); ok {
		return "report_in_sight", ""
	}

	// --- check in ------------------------------------------------------
	if i, ok := phrase(toks, "flight", "level"); ok {
		// "London Control, Speedbird one two three, flight level tree six
		// zero" is a check-in at a level, and the level is what the controller
		// needs: FL360, not the digits that happen to follow the word.
		v, _ := level(toks, i-2)
		return "checkin", v
	}
	if i, ok := any(toks, "with you", "passing", "level at", "level"); ok {
		v, _ := level(toks, i)
		if v == "" {
			// "Heathrow Control, Speedbird one two three, 15000, with you"
			// puts the level before the phrase that identifies the check-in.
			v = findLevel(toks)
		}
		// "passing" or "level" with no level heard is no check-in: the level
		// is what it carries.
		if v == "" && !has(toks, "with you") {
			return "", ""
		}
		return "checkin", v
	}
	return "", ""
}

// parseRequest is the "request" rule of atc.grxml.
func parseRequest(toks []string) (intent, value string) {
	if _, ok := any(toks, "request", "requesting", "we would like"); ok {
		switch {
		case has(toks, "pushback", "push back", "push"):
			return "request_pushback", ""
		case has(toks, "taxi"):
			return "request_taxi", ""
		case has(toks, "takeoff", "departure"):
			return "request_takeoff", ""
		case has(toks, "landing"):
			return "request_landing", ""
		case has(toks, "clearance", "ifr clearance", "start up"):
			return "request_clearance", ""
		}
	}
	if i, ok := any(toks, "request direct", "requesting direct", "direct to", "direct"); ok {
		if v, _ := letters(toks, i); len(v) >= 3 {
			return "request_direct", v
		}
		return "request_direct", ""
	}
	if i, ok := any(toks, "request climb", "requesting climb", "request higher", "higher"); ok {
		v, _ := level(toks, skipWord(toks, i, "to"))
		return "request_climb", v
	}
	if i, ok := any(toks, "request descent", "requesting descent", "request lower", "lower"); ok {
		v, _ := level(toks, skipWord(toks, i, "to"))
		return "request_descent", v
	}
	if i, ok := any(toks, "ils approach", "the ils", "visual approach", "rnav approach"); ok {
		return "request_approach", runway(toks, i)
	}
	// "request turn 20 degrees right due to weather" — a deviation off the
	// cleared track, which is one of the commonest requests there is and was
	// not covered at all.
	if has(toks, "deviation", "deviate", "degrees", "weather") {
		if v := deviation(toks); v != "" {
			return "request_deviation", v
		}
		if has(toks, "deviation", "deviate") {
			return "request_deviation", direction(toks)
		}
	}

	return "", ""
}

// emergencyNature extracts what is wrong, when the pilot says so in one of the
// standard forms. It is best effort: the intent is what the controller acts
// on, and an unrecognised nature must never downgrade a mayday.
var natures = map[string]string{
	"engine failure": "engine_failure", "engine fire": "engine_fire",
	"fire on board": "fire", "smoke in the cockpit": "smoke", "smoke": "smoke", "smoking": "smoke", "engine fare": "engine_failure", "low view": "low_fuel",
	"low fuel": "low_fuel", "fuel emergency": "low_fuel", "minimum fuel": "low_fuel",
	"medical emergency": "medical", "medical": "medical",
	"hydraulic failure": "hydraulic", "electrical failure": "electrical",
	"depressurisation": "depressurisation", "depressurization": "depressurisation",
	"bird strike": "bird_strike", "engine out": "engine_failure",
	"gear problem": "gear", "unlawful interference": "hijack",
}

func emergencyNature(toks []string) string {
	best := ""
	bestLen := 0
	for phraseText, code := range natures {
		words := strings.Fields(phraseText)
		if _, ok := phrase(toks, words...); ok && len(words) > bestLen {
			best, bestLen = code, len(words)
		}
	}
	return best
}

// deviation extracts "20 degrees right" as "20R": the angle immediately before
// the word "degrees", and the first direction after it.
func deviation(toks []string) string {
	for i, t := range toks {
		if t != "degrees" && t != "degree" {
			continue
		}
		num := ""
		for j := i - 1; j >= 0; j-- {
			if d, ok := digitWord[toks[j]]; ok {
				num = string(d) + num
				continue
			}
			if num == "" && isNumeric(toks[j]) {
				num = toks[j]
			}
			break
		}
		if num == "" {
			continue
		}
		if d := direction(toks[i:]); d != "" {
			return num + d
		}
		return num
	}
	return ""
}

// direction returns "L" or "R" for the first left or right in toks.
func direction(toks []string) string {
	for _, t := range toks {
		switch t {
		case "right", "starboard":
			return "R"
		case "left", "port":
			return "L"
		}
	}
	return ""
}

// isClearanceReadback distinguishes a departure clearance from the other
// things a pilot says "cleared" about. A landing or approach clearance is not
// one, and is matched by its own rule above.
func isClearanceReadback(toks []string) bool {
	if !has(toks, "cleared", "clear") {
		return false
	}
	if _, ok := phrase(toks, "to", "land"); ok {
		return false
	}
	if has(toks, "approach", "takeoff", "take off") {
		return false
	}
	if has(toks, "departure", "sid", "cleared via") {
		return true
	}
	// "cleared to <somewhere>, squawk 4321" with no SID named.
	if i, ok := any(toks, "squawk"); ok {
		v, _ := digits(toks, i)
		return len(v) == 4
	}
	return false
}

// indexAfter returns the position just past word, or len(toks) if absent.
func indexAfter(toks []string, word string) int {
	if i, ok := phrase(toks, word); ok {
		return i
	}
	return len(toks)
}

// clearanceDetail pulls the SID and the cleared level out of a clearance
// readback, for the application to check against what it issued.
func clearanceDetail(toks []string, into map[string]string) {
	if i, ok := phrase(toks, "departure"); ok && i >= 2 {
		// The words before "departure" name the SID: "buzad one golf".
		name := strings.ToUpper(toks[i-2])
		if _, isDigit := digitWord[toks[i-2]]; isDigit && i >= 3 {
			name = strings.ToUpper(toks[i-3])
		}
		if name != "" {
			into["sid"] = name
		}
	}
	if v := findLevel(toks); v != "" {
		into["level"] = v
	}
}

func has(toks []string, words ...string) bool {
	_, ok := any(toks, words...)
	return ok
}

func skipWord(toks []string, i int, w string) int {
	if i < len(toks) && toks[i] == w {
		return i + 1
	}
	return i
}

// skipStation steps over "tower", "approach" and friends between "contact" and
// the frequency.
func skipStation(toks []string, i int) int {
	stations := map[string]bool{
		"tower": true, "ground": true, "approach": true, "departure": true,
		"center": true, "centre": true, "radar": true, "director": true,
		"delivery": true, "on": true,
	}
	for i < len(toks) && stations[toks[i]] {
		i++
	}
	// A named station ("praha radar") may precede the known word.
	for i < len(toks) {
		if _, isDigit := digitWord[toks[i]]; isDigit {
			break
		}
		i++
	}
	return i
}

func runway(toks []string, i int) string {
	d, j := digits(toks, i)
	if len(d) < 1 || len(d) > 2 {
		return ""
	}
	if len(d) == 1 {
		d = "0" + d
	}
	if j < len(toks) {
		switch toks[j] {
		case "left":
			return d + "L"
		case "right":
			return d + "R"
		case "center", "centre":
			return d + "C"
		}
	}
	return d
}

// route parses a taxi route: "alpha three then bravo" -> "A3 B".
func route(toks []string, i int) string {
	var parts []string
	for i < len(toks) {
		if toks[i] == "then" || toks[i] == "and" {
			i++
			continue
		}
		// One taxiway at a time, as the controller parser reads them:
		// "bravo alpha" is B A, never a taxiway BA.
		v, j := taxiway(toks, i)
		if v == "" {
			break
		}
		parts = append(parts, v)
		i = j
	}
	return strings.Join(parts, " ")
}
