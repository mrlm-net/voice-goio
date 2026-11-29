package fake

import (
	"testing"

	voicegoio "github.com/mrlm-net/voice-goio"
)

func TestExpect(t *testing.T) {
	p := NewParser()
	p.SetCallsigns([]voicegoio.Callsign{{ICAO: "CSA1234"}, {ICAO: "BAW123"}, {ICAO: "OK-ABC"}})
	exp := func(intent, cs, v string) map[string]string {
		return map[string]string{voicegoio.TagIntent: intent, voicegoio.TagCallsign: cs, voicegoio.TagValue: v}
	}
	for _, c := range []struct {
		name, say               string
		expect                  []map[string]string
		intent, callsign, value string
		expected, readback      string
	}{
		{"garbled callsign, expected value", "yes niner lines one two three four maintaining five thousand",
			[]map[string]string{exp("readback_altitude", "CSA1234", "5000")}, "readback_altitude", "CSA1234", "5000", "true", ""},
		{"misheard word, expected code", "oscar kilo alpha bravo charlie walk four three two one", // walk is squawk already; still fine
			[]map[string]string{exp("readback_squawk", "OK-ABC", "4321")}, "readback_squawk", "OK-ABC", "4321", "", ""},
		{"misheard keyword, expected code", "oscar kilo alpha bravo charlie wok four three two one",
			[]map[string]string{exp("readback_squawk", "OK-ABC", "4321")}, "readback_squawk", "OK-ABC", "4321", "true", ""},
		{"no callsign heard", "contact tower one one eight decimal one zero",
			[]map[string]string{exp("readback_frequency", "BAW123", "118.10")}, "readback_frequency", "BAW123", "118.10", "true", ""},
		{"readback error, heard clearly", "speedbird one two three descending flight level one two zero",
			[]map[string]string{exp("readback_altitude", "BAW123", "FL100")}, "readback_altitude", "BAW123", "FL120", "", "mismatch"},
		{"another aircraft, heard clearly", "oscar kilo alpha bravo charlie maintaining five thousand",
			[]map[string]string{exp("readback_altitude", "CSA1234", "5000")}, "readback_altitude", "OK-ABC", "5000", "", ""},
		{"the flight number is no value", "csa lines one two three four wok",
			[]map[string]string{exp("readback_squawk", "CSA1234", "1234")}, "say_again", "CSA1234", "", "", ""},
		{"two expectations fit", "maintaining five thousand",
			[]map[string]string{exp("readback_altitude", "CSA1234", "5000"), exp("readback_altitude", "BAW123", "5000")}, "readback_altitude", "", "5000", "", ""},
		{"distress outranks", "mayday mayday mayday five thousand",
			[]map[string]string{exp("readback_altitude", "CSA1234", "5000")}, "mayday", "", "", "", ""},
		{"nothing expected", "yes niner lines one two three four maintaining five thousand",
			nil, "readback_altitude", "", "5000", "", ""},
	} {
		p.Expect(c.expect...)
		r := p.Parse(c.say)
		tg := r.Tags
		if tg[voicegoio.TagIntent] != c.intent || tg[voicegoio.TagCallsign] != c.callsign || tg[voicegoio.TagValue] != c.value ||
			tg[TagExpected] != c.expected || tg[TagReadback] != c.readback {
			t.Errorf("%s: %q: got %v", c.name, c.say, tg)
		}
	}
}
