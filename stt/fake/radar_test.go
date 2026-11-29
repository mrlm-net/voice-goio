package fake

import (
	"maps"
	"testing"

	voicegoio "github.com/mrlm-net/voice-goio"
)

// The approach and en-route instructions as whisper hears a real voice
// (the pilot grammar's deviations, shared through grammar.Heard), the
// values that cannot be, and the tower's instructions left alone.
func TestControllerRadar(t *testing.T) {
	p := NewControllerParser()
	p.SetCallsigns([]voicegoio.Callsign{{ICAO: "DLH4EK"}, {ICAO: "CSA1234"}, {ICAO: "BAW123"}})
	for _, c := range []struct {
		say  string
		want map[string]string
	}{
		// Accent deviations, as the pilot grammar takes them.
		{"Lufthansa four echo kilo this send flight level eight zero", map[string]string{"intent": "descend", "callsign": "DLH4EK", "value": "FL80"}},
		{"Lufthansa four echo kilo turn left adding two seven zero", map[string]string{"intent": "heading", "callsign": "DLH4EK", "value": "270", "turn": "left"}},
		{"Speedbird one two three walk four three two one", map[string]string{"intent": "squawk", "callsign": "BAW123", "value": "4321"}},
		{"Speedbird one two three squawk for tree two one", map[string]string{"intent": "squawk", "callsign": "BAW123", "value": "4321"}},
		{"Speedbird one two three reduce speed to five zero knots", map[string]string{"intent": "speed", "callsign": "BAW123", "value": "250", "adjust": "reduce"}},
		{"Speedbird one two three report establish", map[string]string{"intent": "report", "callsign": "BAW123", "value": "established"}},
		{"lafansa four echo kilo descend flight level one two zero", map[string]string{"intent": "descend", "callsign": "DLH4EK", "value": "FL120"}},
		// Approach names as whisper may write them.
		{"Lufthansa four echo kilo cleared i l s approach runway two four", map[string]string{"intent": "approach", "callsign": "DLH4EK", "value": "24", "approach_type": "ils"}},
		{"Lufthansa four echo kilo cleared r-nav approach runway two four", map[string]string{"intent": "approach", "callsign": "DLH4EK", "value": "24", "approach_type": "rnav"}},
		{"Lufthansa four echo kilo cleared for the localiser runway two four", map[string]string{"intent": "approach", "callsign": "DLH4EK", "value": "24", "approach_type": "localizer"}},
		{"Lufthansa four echo kilo cleared approach", map[string]string{"intent": "approach", "callsign": "DLH4EK"}},
		// A pilot's own correction applies to the controller too.
		{"Speedbird one two three heading two seven zero correction two eight zero", map[string]string{"intent": "heading", "callsign": "BAW123", "value": "280"}},
		// Chained: the first in priority, the others as tags.
		{"Speedbird one two three descend four thousand feet reduce speed two two zero knots squawk ident", map[string]string{
			"intent": "descend", "callsign": "BAW123", "value": "4000", "speed": "220", "adjust": "reduce", "ident": "true"}},
		{"CSA Lines one two three four climb flight level one zero zero direct OKLUK", map[string]string{
			"intent": "climb", "callsign": "CSA1234", "value": "FL100", "direct": "OKLUK"}},
		// Values that cannot be: asked again, nothing sent half heard.
		{"Speedbird one two three heading four five zero", map[string]string{"intent": "say_again", "callsign": "BAW123", "reason": "off_grammar"}},
		{"Speedbird one two three heading two seven", map[string]string{"intent": "say_again", "callsign": "BAW123", "reason": "off_grammar"}},
		{"Speedbird one two three reduce speed two two five knots", map[string]string{"intent": "say_again", "callsign": "BAW123", "reason": "off_grammar"}},
		{"Speedbird one two three descend", map[string]string{"intent": "say_again", "callsign": "BAW123", "reason": "off_grammar"}},
		{"Speedbird one two three turn left heading two seven zero descend flight level one two one", map[string]string{"intent": "say_again", "callsign": "BAW123", "reason": "off_grammar"}},
		{"Speedbird one two three squawk one two three", map[string]string{"intent": "say_again", "callsign": "BAW123", "reason": "off_grammar"}},
		// Not an instruction of these: left as said.
		{"Speedbird one two three fly runway heading", map[string]string{"intent": "say_again", "callsign": "BAW123", "reason": "off_grammar"}},
		{"Speedbird one two three climb and maintain five thousand feet", map[string]string{"intent": "climb", "callsign": "BAW123", "value": "5000"}},
		{"Speedbird one two three direct to the final", map[string]string{"intent": "say_again", "callsign": "BAW123", "reason": "off_grammar"}},
		{"CSA Lines one two three four cleared to Prague", map[string]string{"intent": "say_again", "callsign": "CSA1234", "reason": "off_grammar"}},
		// The tower's: unchanged, a handoff after the vacate is not the intent.
		{"Lufthansa four echo kilo vacate left via lima contact ground", map[string]string{"intent": "vacate", "callsign": "DLH4EK", "value": "L", "side": "left"}},
		{"Lufthansa four echo kilo runway two four cleared to land wind two three zero degrees one two knots", map[string]string{
			"intent": "land", "callsign": "DLH4EK", "value": "24", "wind": "230/12"}},
	} {
		if got := p.Parse(c.say).Tags; !maps.Equal(got, c.want) {
			t.Errorf("%q\n  got  %v\n  want %v", c.say, got, c.want)
		}
	}
}
