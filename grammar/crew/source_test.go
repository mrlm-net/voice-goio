package crew_test

import (
	"testing"

	"github.com/mrlm-net/voice-goio/grammar/crew"
	"github.com/mrlm-net/voice-goio/stt/whisper"
)

// One path for every source: a raw whisper transcript, the same after
// whisper.Spoken, and the words SAPI returns for the grammar are one result.
func TestSameFromEverySource(t *testing.T) {
	for _, c := range []struct{ whisper, sapi string }{
		{"Turn left, heading 270.", "turn left heading two seven zero"},
		{"Climb to 5,000 feet.", "climb to five thousand feet"},
		{"Descend 3500", "descend three thousand five hundred"},
		{"Climb FL120.", "climb flight level one two zero"},
		{"You have control.", "you have control"},
		{"Go-around!", "go around"},
	} {
		raw, ok1 := crew.Parse(c.whisper)
		spoken, ok2 := crew.Parse(whisper.Spoken(c.whisper))
		sapi, ok3 := crew.Parse(c.sapi)
		if !ok1 || !ok2 || !ok3 || raw != spoken || raw != sapi {
			t.Errorf("%q: raw %+v %v, spoken %+v %v, sapi %q %+v %v", c.whisper, raw, ok1, spoken, ok2, c.sapi, sapi, ok3)
		}
	}
}
