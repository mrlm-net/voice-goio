package crew

import "github.com/mrlm-net/voice-goio/grammar"

// english is the English table: airliner MCC wording and the light-aircraft
// wording beside it. To add a language, copy this file as <tag>.go, translate
// the words and list the table in langs (crew.go).
var english = &Lang{
	tag:     "en",
	xmlLang: "en-US",
	heard:   grammar.Heard,
	fixed: []grammar.Command{
		{Intent: IntentMyControls, Phrases: []string{
			"my controls", "I have control", "I have controls", "I have the controls",
			"my aircraft", "my airplane", "I'll take over", "I will take over", "I take over",
			"hand back", "hand it back", "give it back",
		}},
		{Intent: IntentYourControls, Phrases: []string{
			"your controls", "you have control", "you have controls", "you have the controls",
			"your aircraft", "your airplane", "take over", "you take over", "hand over",
			"fly it for me", "you fly",
		}},
		{Intent: IntentGoAround, Phrases: []string{"go around", "going around"}},
		{Intent: IntentAutopilotOn, Phrases: []string{
			"autopilot on", "auto pilot on", "engage autopilot", "autopilot engage", "AP on",
		}},
		{Intent: IntentAutopilotOff, Phrases: []string{
			"autopilot off", "auto pilot off", "disconnect autopilot", "autopilot disconnect", "AP off",
		}},
		{Intent: IntentLevelOff, Phrases: []string{"level off", "level out"}},
		{Intent: IntentTakeUsHome, Phrases: []string{"take us home", "take me home", "fly us home", "bring us home"}},
		{Intent: IntentFollowRoute, Phrases: []string{
			"follow the route", "follow route", "fly the route", "follow the flight plan", "follow the magenta line",
		}},
		{Intent: IntentNextWaypoint, Phrases: []string{"next waypoint", "next way point"}},
	},

	headingWords: []string{"heading"},
	turnWords:    []string{"turn"},
	left:         []string{"left"},
	right:        []string{"right"},
	relative:     []string{"degrees", "degree"},

	climb:       [][]string{{"climb"}, {"climbing"}},
	descend:     [][]string{{"descend"}, {"descent"}, {"descending"}},
	altitude:    [][]string{{"altitude"}, {"maintain"}, {"level", "off"}, {"level", "out"}},
	fillers:     []string{"to", "and", "maintain", "altitude", "at", "up", "down", "now"},
	flightLevel: [][]string{{"flight", "level"}},
	feet:        []string{"feet", "foot", "ft"},

	digits: map[string]int{
		"zero": 0, "oh": 0, "one": 1, "two": 2, "three": 3, "tree": 3, "four": 4, "fower": 4,
		"five": 5, "fife": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "niner": 9,
	},
	spelt: [10]string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"},
	ones: map[string]int{
		"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	},
	teens: map[string]int{
		"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15,
		"sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19,
	},
	tens: map[string]int{
		"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
	},
	hundred:  []string{"hundred"},
	thousand: []string{"thousand"},
	and:      []string{"and"},
}
