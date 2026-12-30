package crew

import (
	"encoding/xml"
	"fmt"
	"sort"
	"strings"

	"github.com/mrlm-net/voice-goio/grammar"
)

// SRGS is the language's grammar for SAPI (sapi.Options.Grammar): every
// fixed phrase, and the value phrases with their numbers in the
// phraseology's forms — a heading as three digits ("turn left heading two
// seven zero"), an altitude in thousands and hundreds ("climb to five
// thousand five hundred feet") or as a flight level of two or three digits
// ("descend flight level eight zero"). Cardinals ("ninety", "thirty five
// hundred") are Parse's only.
//
// Its tags are Result.Tags' names (intent, heading, turn, altitude, fl,
// vertical); the root rule is "transmission" with the optional "callsign"
// rule before it, as grammar.Commands. Feed the recognised text to Parse as
// from any other recogniser, so the values are checked the same way.
func (l *Lang) SRGS() (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="UTF-8"?>
<grammar version="1.0" xml:lang="%s" mode="voice" root="transmission"
         tag-format="semantics/1.0"
         xmlns="http://www.w3.org/2001/06/grammar">
  <rule id="transmission" scope="public">
    <item repeat="0-1"><ruleref uri="#callsign"/><tag>out.callsign=rules.callsign;</tag></item>
    <one-of>
`, l.xmlLang)
	for _, c := range l.fixed {
		for _, p := range c.Phrases {
			words := grammar.Words(p)
			if len(words) == 0 {
				return "", fmt.Errorf("crew: %s: intent %q: phrase %q has no words", l.tag, c.Intent, p)
			}
			b.WriteString("      <item>")
			escape(&b, strings.Join(words, " "))
			fmt.Fprintf(&b, `<tag>out.intent="%s";</tag></item>`+"\n", c.Intent)
		}
	}

	// A heading: [turn] [left|right] heading d d d, or turn left|right d d d.
	digit := func(prop string, first bool) string {
		if first {
			return fmt.Sprintf(`<ruleref uri="#digit"/><tag>out.%s=rules.digit;</tag>`, prop)
		}
		return fmt.Sprintf(`<ruleref uri="#digit"/><tag>out.%s=out.%s+rules.digit;</tag>`, prop, prop)
	}
	heading3 := digit("heading", true) + digit("heading", false) + digit("heading", false)
	sides := oneOf(l.left, `<tag>out.turn="left";</tag>`) + oneOf(l.right, `<tag>out.turn="right";</tag>`)
	fmt.Fprintf(&b, `      <item>
        <item repeat="0-1">%s</item>
        <item repeat="0-1"><one-of>%s</one-of></item>
        %s %s<tag>out.intent="heading";</tag>
      </item>
      <item>
        %s <one-of>%s</one-of> %s<tag>out.intent="heading";</tag>
      </item>
`, words(l.turnWords), sides, words(l.headingWords), heading3, words(l.turnWords), sides, heading3)

	// An altitude: a trigger, fillers, flight level dd[d] or d[d] thousand
	// [d hundred] [feet].
	var trig strings.Builder
	for _, p := range l.climb {
		fmt.Fprintf(&trig, `<item>%s<tag>out.vertical="climb";</tag></item>`, phrase(p))
	}
	for _, p := range l.descend {
		fmt.Fprintf(&trig, `<item>%s<tag>out.vertical="descend";</tag></item>`, phrase(p))
	}
	for _, p := range l.altitude {
		fmt.Fprintf(&trig, `<item>%s</item>`, phrase(p))
	}
	fill := words(l.fillers)
	fl := fmt.Sprintf(`%s %s %s<item repeat="0-1">%s</item><tag>out.altitude=out.fl+"00";</tag>`,
		phrases(l.flightLevel), digit("fl", true), digit("fl", false), digit("fl", false))
	ft := fmt.Sprintf(`%s<item repeat="0-1">%s</item> %s<tag>out.altitude=out.altitude+"000";</tag>`+
		`<item repeat="0-1"><ruleref uri="#digit"/> %s<tag>out.altitude=out.altitude.substring(0, out.altitude.length-3)+rules.digit+"00";</tag></item>`+
		`<item repeat="0-1">%s</item>`,
		digit("altitude", true), digit("altitude", false), words(l.thousand), words(l.hundred), words(l.feet))
	fmt.Fprintf(&b, `      <item>
        <one-of>%s</one-of>
        <item repeat="0-%d">%s</item>
        <one-of><item>%s</item><item>%s</item></one-of><tag>out.intent="altitude";</tag>
      </item>
      <item>%s<tag>out.intent="altitude";</tag></item>
`, trig.String(), maxFill, fill, fl, ft, fl)

	b.WriteString(`    </one-of>
  </rule>

  <rule id="digit" scope="private">
    <one-of>
`)
	byDigit := map[int][]string{}
	for w, d := range l.digits {
		byDigit[d] = append(byDigit[d], w)
	}
	for d := 0; d <= 9; d++ {
		ws := byDigit[d]
		sort.Strings(ws)
		fmt.Fprintf(&b, "      <item>%s<tag>out=\"%d\";</tag></item>\n", words(ws), d)
	}
	b.WriteString(`    </one-of>
  </rule>

  <!-- Rebuilt at runtime by SetCallsigns. Present so the grammar compiles standalone. -->
  <rule id="callsign" scope="public">
    <one-of>
      <item>unknown traffic<tag>out="UNKNOWN";</tag></item>
    </one-of>
  </rule>
</grammar>
`)
	return b.String(), nil
}

func escape(b *strings.Builder, s string) { _ = xml.EscapeText(b, []byte(s)) }

// words is one of the words, as SRGS: a single word bare.
func words(ws []string) string {
	if len(ws) == 1 {
		return xmlText(ws[0])
	}
	var b strings.Builder
	b.WriteString("<one-of>")
	for _, w := range ws {
		b.WriteString("<item>" + xmlText(w) + "</item>")
	}
	b.WriteString("</one-of>")
	return b.String()
}

// oneOf is an item per word, each with tag.
func oneOf(ws []string, tag string) string {
	var b strings.Builder
	for _, w := range ws {
		b.WriteString("<item>" + xmlText(w) + tag + "</item>")
	}
	return b.String()
}

func phrase(p []string) string { return xmlText(strings.Join(p, " ")) }

func phrases(ps [][]string) string {
	if len(ps) == 1 {
		return phrase(ps[0])
	}
	var b strings.Builder
	b.WriteString("<one-of>")
	for _, p := range ps {
		b.WriteString("<item>" + phrase(p) + "</item>")
	}
	b.WriteString("</one-of>")
	return b.String()
}

func xmlText(s string) string {
	var b strings.Builder
	escape(&b, s)
	return b.String()
}
