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
var liveFloor = map[string]int{
	"live-cz-base.jsonl":  49,
	"live-cz-small.jsonl": 53,
}

// TestLiveCorpus replays what whisper heard from a real speaker
// (testdata/stt/live-*.jsonl) through Written, Spoken and the parser.
func TestLiveCorpus(t *testing.T) {
	for name, floor := range liveFloor {
		t.Run(name, func(t *testing.T) {
			f, err := os.Open(filepath.Join("..", "..", "testdata", "stt", name))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			p := fake.NewParser()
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
