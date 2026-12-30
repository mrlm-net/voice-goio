package crew

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/mrlm-net/voice-goio/grammar"
)

func TestParse(t *testing.T) {
	for _, c := range []struct {
		text string
		want Result
	}{
		// Handover.
		{"My controls.", Result{Intent: IntentMyControls}},
		{"I have control", Result{Intent: IntentMyControls}},
		{"Okay, I have the controls", Result{Intent: IntentMyControls}},
		{"my control", Result{Intent: IntentMyControls}}, // a long word near
		{"I'll take over", Result{Intent: IntentMyControls}},
		{"hand it back", Result{Intent: IntentMyControls}},
		{"Hand back, please.", Result{Intent: IntentMyControls}},
		{"Your controls.", Result{Intent: IntentYourControls}},
		{"You have control", Result{Intent: IntentYourControls}},
		{"take over", Result{Intent: IntentYourControls}},
		{"Can you take over?", Result{Intent: IntentYourControls}},
		{"Fly it for me", Result{Intent: IntentYourControls}},
		// Go-around.
		{"Go around!", Result{Intent: IntentGoAround}},
		{"go-around", Result{Intent: IntentGoAround}},
		{"Going around, flaps.", Result{Intent: IntentGoAround}},
		{"Go around, heading 270", Result{Intent: IntentGoAround, Heading: 270}},
		// Autopilot.
		{"Autopilot on", Result{Intent: IntentAutopilotOn}},
		{"auto pilot on", Result{Intent: IntentAutopilotOn}},
		{"engage autopilot", Result{Intent: IntentAutopilotOn}},
		{"AP on", Result{Intent: IntentAutopilotOn}},
		{"Autopilot off.", Result{Intent: IntentAutopilotOff}},
		{"disconnect autopilot", Result{Intent: IntentAutopilotOff}},
		{"AP off", Result{Intent: IntentAutopilotOff}},
		// Heading, digits as words or numerals.
		{"heading two seven zero", Result{Intent: IntentHeading, Heading: 270}},
		{"Heading 270.", Result{Intent: IntentHeading, Heading: 270}},
		{"HEADING 270°", Result{Intent: IntentHeading, Heading: 270}},
		{"turn left heading two seven zero", Result{Intent: IntentHeading, Heading: 270, Turn: TurnLeft}},
		{"Turn right, heading 090", Result{Intent: IntentHeading, Heading: 90, Turn: TurnRight}},
		{"turn right heading zero niner zero", Result{Intent: IntentHeading, Heading: 90, Turn: TurnRight}},
		{"left heading three six zero", Result{Intent: IntentHeading, Heading: 360, Turn: TurnLeft}},
		{"turn left two seven zero", Result{Intent: IntentHeading, Heading: 270, Turn: TurnLeft}},
		{"heading ninety", Result{Intent: IntentHeading, Heading: 90}},
		{"heading two seventy", Result{Intent: IntentHeading, Heading: 270}},
		{"heading one eighty", Result{Intent: IntentHeading, Heading: 180}},
		{"heading two hundred seventy", Result{Intent: IntentHeading, Heading: 270}},
		{"climb to 5,000 ft", Result{Intent: IntentAltitude, AltitudeFt: 5000, Vertical: VerticalClimb}},
		{"heading 2 7 0", Result{Intent: IntentHeading, Heading: 270}},
		{"Captain, heading two seven zero please", Result{Intent: IntentHeading, Heading: 270}},
		{"adding two seven zero", Result{Intent: IntentHeading, Heading: 270}},                            // grammar.Heard
		{"heading two seven zero correction two eight zero", Result{Intent: IntentHeading, Heading: 280}}, // a correction
		{"heading tree six zero", Result{Intent: IntentHeading, Heading: 360}},
		// Altitude in thousands and hundreds, numerals, flight levels.
		{"altitude five thousand", Result{Intent: IntentAltitude, AltitudeFt: 5000}},
		{"Climb 5000", Result{Intent: IntentAltitude, AltitudeFt: 5000, Vertical: VerticalClimb}},
		{"climb to 5,000 feet", Result{Intent: IntentAltitude, AltitudeFt: 5000, Vertical: VerticalClimb}},
		{"climb 5000ft", Result{Intent: IntentAltitude, AltitudeFt: 5000, Vertical: VerticalClimb}},
		{"descend three thousand", Result{Intent: IntentAltitude, AltitudeFt: 3000, Vertical: VerticalDescend}},
		{"descend to three thousand five hundred feet", Result{Intent: IntentAltitude, AltitudeFt: 3500, Vertical: VerticalDescend}},
		{"Descend 3500.", Result{Intent: IntentAltitude, AltitudeFt: 3500, Vertical: VerticalDescend}},
		{"climb and maintain one zero thousand", Result{Intent: IntentAltitude, AltitudeFt: 10000, Vertical: VerticalClimb}},
		{"climb ten thousand", Result{Intent: IntentAltitude, AltitudeFt: 10000, Vertical: VerticalClimb}},
		{"descend thirty five hundred", Result{Intent: IntentAltitude, AltitudeFt: 3500, Vertical: VerticalDescend}},
		{"climb fifteen thousand five hundred", Result{Intent: IntentAltitude, AltitudeFt: 15500, Vertical: VerticalClimb}},
		{"maintain two thousand", Result{Intent: IntentAltitude, AltitudeFt: 2000}},
		{"climb to 500 feet", Result{Intent: IntentAltitude, AltitudeFt: 500, Vertical: VerticalClimb}},
		{"climb to flight level one two zero", Result{Intent: IntentAltitude, AltitudeFt: 12000, FL: 120, Vertical: VerticalClimb}},
		{"Climb FL120", Result{Intent: IntentAltitude, AltitudeFt: 12000, FL: 120, Vertical: VerticalClimb}},
		{"climb to FL 350", Result{Intent: IntentAltitude, AltitudeFt: 35000, FL: 350, Vertical: VerticalClimb}},
		{"descend flight level 80", Result{Intent: IntentAltitude, AltitudeFt: 8000, FL: 80, Vertical: VerticalDescend}},
		{"this send three thousand", Result{Intent: IntentAltitude, AltitudeFt: 3000, Vertical: VerticalDescend}}, // grammar.Heard
		{"flight level one two zero", Result{Intent: IntentAltitude, AltitudeFt: 12000, FL: 120}},
		{"climb to flight level niner zero", Result{Intent: IntentAltitude, AltitudeFt: 9000, FL: 90, Vertical: VerticalClimb}},
		// Heading and altitude together: the first said is the intent.
		{"turn left heading 270, climb 5000", Result{Intent: IntentHeading, Heading: 270, Turn: TurnLeft, AltitudeFt: 5000, Vertical: VerticalClimb}},
		{"climb 5000 then heading 270", Result{Intent: IntentAltitude, Heading: 270, AltitudeFt: 5000, Vertical: VerticalClimb}},
		// Light-aircraft wording.
		{"Level off", Result{Intent: IntentLevelOff}},
		{"level off at five thousand", Result{Intent: IntentLevelOff, AltitudeFt: 5000}},
		{"Take us home.", Result{Intent: IntentTakeUsHome}},
		{"please take me home", Result{Intent: IntentTakeUsHome}},
		{"Follow the route", Result{Intent: IntentFollowRoute}},
		{"follow the flight plan", Result{Intent: IntentFollowRoute}},
		{"Next waypoint", Result{Intent: IntentNextWaypoint}},
		{"go to the next waypoint", Result{Intent: IntentNextWaypoint}},
	} {
		got, ok := Parse(c.text)
		if !ok || got != c.want {
			t.Errorf("Parse(%q) = %+v, %v; want %+v", c.text, got, ok, c.want)
		}
	}
}

// Near misses: a value word with no value, a value that cannot be, the
// words of a command in a sentence that is not one.
func TestParseNoMatch(t *testing.T) {
	for _, text := range []string{
		"",
		"...",
		"heading",
		"turn left heading",
		"heading zero",
		"heading three seven zero",    // above 360
		"heading two seven zero zero", // four digits
		"turn left thirty degrees",    // a relative turn, not a heading
		"we climb nicely today",       // climb with no altitude
		"climb",
		"descend now",
		"climb one two zero", // 120 ft: no altitude
		"climb 5050",         // not a multiple of 100
		"climb to 70000",     // above 60000 ft
		"flight level",
		"flight level five",            // one digit
		"flight level seven zero zero", // above 600
		"autopilot",
		"go",
		"controls",
		"the route was nice",
		"turn left",
		"left",
		"five thousand", // no trigger
		"two seven zero",
	} {
		if got, ok := Parse(text); ok {
			t.Errorf("Parse(%q) = %+v, want no command", text, got)
		}
	}
}

func TestTags(t *testing.T) {
	r, _ := Parse("turn left heading 270 climb FL120")
	got := r.Tags()
	want := map[string]string{"intent": "heading", "heading": "270", "turn": "left", "altitude": "12000", "fl": "120", "vertical": "climb"}
	if len(got) != len(want) {
		t.Fatalf("Tags = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("Tags[%q] = %q, want %q", k, got[k], v)
		}
	}
	if g := (Result{Intent: IntentGoAround}).Tags(); len(g) != 1 || g["intent"] != "go_around" {
		t.Errorf("go around Tags = %v", g)
	}
}

func TestFor(t *testing.T) {
	for _, tag := range []string{"en", "EN", "en-US", "en_GB"} {
		if l, ok := For(tag); !ok || l.Tag() != "en" {
			t.Errorf("For(%q) = %v, %v", tag, l, ok)
		}
	}
	if _, ok := For("cs"); ok {
		t.Error("For(cs): not shipped")
	}
	if got := Languages(); len(got) != 1 || got[0] != "en" {
		t.Errorf("Languages = %v", got)
	}
}

// The fixed phrases are a plain grammar.Command list: Match, Find and
// grammar.Commands take them as they are, and they agree with Parse.
func TestCommands(t *testing.T) {
	cmds := Commands()
	if _, err := grammar.Commands(cmds); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range cmds {
		for _, p := range c.Phrases {
			key := strings.Join(grammar.Words(p), " ")
			if seen[key] {
				t.Errorf("phrase %q twice", p)
			}
			seen[key] = true
			if i, ok := grammar.Match(cmds, p); !ok || i != c.Intent {
				t.Errorf("Match(%q) = %q, %v; want %q", p, i, ok, c.Intent)
			}
			if r, ok := Parse(p); !ok || r.Intent != c.Intent {
				t.Errorf("Parse(%q) = %+v, %v; want %q", p, r, ok, c.Intent)
			}
		}
	}
	cmds[0].Phrases[0] = "changed"
	if Commands()[0].Phrases[0] == "changed" {
		t.Error("Commands is not a copy")
	}
}

// The SRGS is XML with the root, digit and callsign rules, every fixed
// phrase and the value items tagged.
func TestSRGS(t *testing.T) {
	g, err := SRGS()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		XMLName xml.Name `xml:"grammar"`
		Root    string   `xml:"root,attr"`
		Lang    string   `xml:"lang,attr"`
		Rules   []struct {
			ID    string `xml:"id,attr"`
			Scope string `xml:"scope,attr"`
		} `xml:"rule"`
	}
	if err := xml.Unmarshal([]byte(g), &doc); err != nil {
		t.Fatalf("not XML: %v\n%s", err, g)
	}
	if doc.Root != "transmission" || doc.Lang != "en-US" {
		t.Errorf("root %q lang %q", doc.Root, doc.Lang)
	}
	ids := map[string]string{}
	for _, r := range doc.Rules {
		ids[r.ID] = r.Scope
	}
	if ids["transmission"] != "public" || ids["callsign"] != "public" || ids["digit"] != "private" || len(ids) != 3 {
		t.Errorf("rules %v", ids)
	}
	for _, want := range []string{
		`<item>i have control<tag>out.intent="my_controls";</tag></item>`,
		`<item>go around<tag>out.intent="go_around";</tag></item>`,
		`<item>i&#39;ll take over<tag>out.intent="my_controls";</tag></item>`,
		`out.intent="heading";`, `out.turn="left";`, `out.heading=out.heading+rules.digit;`,
		`out.intent="altitude";`, `out.vertical="climb";`, `out.vertical="descend";`,
		`out.altitude=out.fl+"00";`, `out.altitude=out.altitude+"000";`,
		`<item><one-of><item>nine</item><item>niner</item></one-of><tag>out="9";</tag></item>`,
	} {
		if !strings.Contains(g, want) {
			t.Errorf("SRGS lacks %s", want)
		}
	}
}
