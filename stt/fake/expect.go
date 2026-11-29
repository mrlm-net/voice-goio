package fake

import (
	"strings"

	voicegoio "github.com/mrlm-net/voice-goio"
)

// TagExpected is set to "true" on a readback recognised with the help of
// what the controller expected (Expect): its callsign was not heard clearly,
// or its words were not, but the value it carries is the one expected.
const TagExpected = "expected"

// TagReadback is set to "mismatch" when a readback was heard clearly with
// another value than the one expected: a readback error the controller
// corrects ("negative, maintain five thousand"). TagExpectedValue then
// holds the value expected.
const (
	TagReadback      = "readback"
	TagExpectedValue = "expected_value"
	ReadbackMismatch = "mismatch"
)

// Expect sets the readbacks the controller waits for, as the tags they
// would carry (intent, callsign, value): the instructions just given. A
// readback is then understood the way a controller who knows what was said
// understands it, realism first:
//
//   - a transmission carrying the expected value, with its callsign garbled
//     or not heard, or its other words misheard, is that readback (confidence
//     0.85, TagExpected);
//   - a readback heard clearly with another value is a readback error
//     (TagReadback "mismatch"), never corrected to the expected value;
//   - another aircraft's callsign heard clearly is never taken for the
//     expected one.
//
// Only readbacks with a value are expected; Expect() with nothing clears.
func (p *Parser) Expect(expected ...map[string]string) {
	p.expect = p.expect[:0]
	for _, e := range expected {
		if e[voicegoio.TagValue] == "" || e[voicegoio.TagIntent] == "" {
			continue
		}
		c := make(map[string]string, len(e))
		for k, v := range e {
			c[k] = v
		}
		p.expect = append(p.expect, c)
	}
}

// expected applies the expectations to a recognition.
func (p *Parser) expected(toks []string, rec voicegoio.Recognition) voicegoio.Recognition {
	got := rec.Tags
	// Values from what is left once the callsign is taken out: CSA1234 is
	// never a squawk of 1234.
	_, rest, _ := p.matchCallsign(toks)
	heardValues := valuesIn(rest)
	var match map[string]string
	for _, e := range p.expect {
		cs := got[voicegoio.TagCallsign]
		if cs != "" && cs != e[voicegoio.TagCallsign] {
			continue // another aircraft, heard clearly
		}
		if !heardValues[norm(e[voicegoio.TagValue])] {
			if got[voicegoio.TagIntent] == e[voicegoio.TagIntent] && got[voicegoio.TagValue] != "" &&
				cs == e[voicegoio.TagCallsign] && rec.Confidence >= 0.85 {
				// The readback, heard clearly, with another value.
				rec.Tags[TagReadback] = ReadbackMismatch
				rec.Tags[TagExpectedValue] = e[voicegoio.TagValue]
				return rec
			}
			continue
		}
		if match != nil {
			return rec // two expectations fit: not guessed
		}
		match = e
	}
	if match == nil {
		return rec
	}
	if got[voicegoio.TagIntent] == match[voicegoio.TagIntent] && got[voicegoio.TagValue] == match[voicegoio.TagValue] &&
		got[voicegoio.TagCallsign] == match[voicegoio.TagCallsign] {
		return rec // heard as expected without help
	}
	if got[voicegoio.TagIntent] == "mayday" || got[voicegoio.TagIntent] == "pan_pan" {
		return rec // distress outranks a readback
	}
	tags := map[string]string{TagExpected: "true"}
	for _, k := range []string{voicegoio.TagIntent, voicegoio.TagCallsign, voicegoio.TagValue} {
		tags[k] = match[k]
	}
	return voicegoio.Recognition{Text: rec.Text, Tags: tags, Confidence: 0.85}
}

// valuesIn is every value the transmission carries, normalised (norm):
// levels, codes, headings, frequencies, runways.
func valuesIn(toks []string) map[string]bool {
	out := map[string]bool{}
	for i := range toks {
		if v, _ := level(toks, i); v != "" {
			out[norm(v)] = true
		}
		if v, _ := digits(toks, i); v != "" {
			out[norm(v)] = true
		}
		if v, _ := frequency(toks, i); v != "" {
			out[norm(v)] = true
		}
		if v := runway(toks, i); v != "" {
			out[norm(v)] = true
		}
	}
	return out
}

// norm is a value as compared: upper case, no spaces, no FL prefix and no
// trailing zeros after a decimal point (118.10 is 118.1).
func norm(v string) string {
	v = strings.ToUpper(strings.ReplaceAll(v, " ", ""))
	v = strings.TrimPrefix(v, "FL")
	if strings.Contains(v, ".") {
		v = strings.TrimRight(v, "0")
	}
	return v
}
