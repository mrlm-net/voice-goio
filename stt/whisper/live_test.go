package whisper

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	voicegoio "github.com/mrlm-net/voice-goio"
	"github.com/mrlm-net/voice-goio/stt/fake"
)

// liveFloor is how many of the live corpus' transmissions must tag
// exactly: a real voice through whisper, so a parser change that loses one
// shows here. Raise it with every deviation accepted; never lower it to
// make a change pass.
//
// controller: the controller grammar; expect: each readback told its
// instruction first (Recognizer.Expect), as the controller knows it.
var liveFloor = []struct {
	file               string
	controller, expect bool
	floor              int
}{
	{"live-cz-base.jsonl", false, false, 49},
	{"live-cz-small.jsonl", false, false, 53},
	{"live-cz2-base.jsonl", false, false, 38},
	{"live-cz2-base.jsonl", false, true, 41},
	{"live-cz2-small.jsonl", false, false, 48},
	{"live-cz2-small.jsonl", false, true, 51},
	{"live-cz2-ctl-base.jsonl", true, false, 30},
	{"live-cz2-ctl-small.jsonl", true, false, 31},
}

// TestLiveCorpus replays what whisper heard from a real speaker
// (testdata/stt/live-*.jsonl) through Written, Spoken and the parser.
func TestLiveCorpus(t *testing.T) {
	for _, lc := range liveFloor {
		name, floor := lc.file, lc.floor
		if lc.expect {
			name += "+expect"
		}
		t.Run(name, func(t *testing.T) {
			f, err := os.Open(filepath.Join("..", "..", "testdata", "stt", lc.file))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			p := fake.NewParser()
			if lc.controller {
				p = fake.NewControllerParser()
			}
			var cs []voicegoio.Callsign
			total, exact := 0, 0
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				var l struct {
					Callsigns []string          `json:"callsigns"`
					Said      string            `json:"said"`
					Heard     string            `json:"heard"`
					Tags      map[string]string `json:"tags"`
				}
				if err := json.Unmarshal([]byte(line), &l); err != nil {
					t.Fatalf("%s: %v", line, err)
				}
				if l.Callsigns != nil {
					cs = cs[:0]
					for _, id := range l.Callsigns {
						cs = append(cs, voicegoio.Callsign{ICAO: id})
					}
					p.SetCallsigns(cs)
					continue
				}
				total++
				if lc.expect && strings.HasPrefix(l.Tags[voicegoio.TagIntent], "readback_") {
					p.Expect(l.Tags)
				} else {
					p.Expect()
				}
				got := p.Parse(Spoken(Written(l.Heard, cs)))
				if got.Confidence < 0.5 {
					got.Tags = map[string]string{voicegoio.TagIntent: voicegoio.IntentSayAgain}
				}
				ok := true
				for _, k := range []string{voicegoio.TagIntent, voicegoio.TagCallsign, voicegoio.TagValue} {
					if got.Tags[k] != l.Tags[k] {
						ok = false
					}
				}
				if ok {
					exact++
					continue
				}
				t.Logf("miss %q\n     heard %q\n     got %v, want %v", l.Said, l.Heard, got.Tags, l.Tags)
			}
			if err := sc.Err(); err != nil {
				t.Fatal(err)
			}
			t.Logf("%d/%d exact", exact, total)
			if exact < floor {
				t.Errorf("%d/%d exact, below the floor %d", exact, total, floor)
			}
		})
	}
}
