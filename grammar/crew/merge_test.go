package crew

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/mrlm-net/voice-goio/grammar"
)

// node is an SRGS element as the test reads it back: a word run, or an
// element with its attributes and children in order.
type node struct {
	name     string
	attrs    map[string]string
	words    []string
	children []*node
}

// srgsDoc is a parsed SRGS document: its root attribute and rules by id.
type srgsDoc struct {
	root  string
	rules map[string]*node
	ids   []string
}

func parseSRGS(t *testing.T, g string) srgsDoc {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(g))
	doc := srgsDoc{rules: map[string]*node{}}
	var stack []*node
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("not XML: %v\n%s", err, g)
		}
		switch tk := tok.(type) {
		case xml.StartElement:
			n := &node{name: tk.Name.Local, attrs: map[string]string{}}
			for _, a := range tk.Attr {
				n.attrs[a.Name.Local] = a.Value
			}
			if n.name == "grammar" {
				doc.root = n.attrs["root"]
			}
			if n.name == "rule" {
				doc.ids = append(doc.ids, n.attrs["id"])
				doc.rules[n.attrs["id"]] = n
			}
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				p.children = append(p.children, n)
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) == 0 || stack[len(stack)-1].name == "tag" {
				continue
			}
			if ws := strings.Fields(string(tk)); len(ws) > 0 {
				p := stack[len(stack)-1]
				p.children = append(p.children, &node{words: ws})
			}
		}
	}
	return doc
}

// accepts is whether the rule named id says exactly words.
func (d srgsDoc) accepts(id string, words []string) bool {
	return d.seq(d.rules[id].children, words, 0, func(end int) bool { return end == len(words) })
}

// seq matches the nodes in order from pos, calling k with each end
// position until one is accepted.
func (d srgsDoc) seq(ns []*node, words []string, pos int, k func(int) bool) bool {
	if len(ns) == 0 {
		return k(pos)
	}
	return d.one(ns[0], words, pos, func(next int) bool { return d.seq(ns[1:], words, next, k) })
}

func (d srgsDoc) one(n *node, words []string, pos int, k func(int) bool) bool {
	switch {
	case n.words != nil:
		if pos+len(n.words) > len(words) {
			return false
		}
		for i, w := range n.words {
			if words[pos+i] != w {
				return false
			}
		}
		return k(pos + len(n.words))
	case n.name == "tag":
		return k(pos)
	case n.name == "one-of":
		for _, c := range n.children {
			if d.one(c, words, pos, k) {
				return true
			}
		}
		return false
	case n.name == "ruleref":
		r, ok := d.rules[strings.TrimPrefix(n.attrs["uri"], "#")]
		return ok && d.seq(r.children, words, pos, k)
	case n.name == "item":
		lo, hi := 1, 1
		if rep := n.attrs["repeat"]; rep != "" {
			a, b, _ := strings.Cut(rep, "-")
			lo, _ = strconv.Atoi(a)
			hi, _ = strconv.Atoi(b)
		}
		var rep func(count, at int) bool
		rep = func(count, at int) bool {
			if count >= lo && k(at) {
				return true
			}
			if count == hi {
				return false
			}
			return d.seq(n.children, words, at, func(next int) bool { return next > at && rep(count+1, next) })
		}
		return rep(0, pos)
	}
	return d.seq(n.children, words, pos, k)
}

// appCommands are an application's own phrases, as it gives grammar.Commands.
var appCommands = []grammar.Command{
	{Intent: "gear_up", Phrases: []string{"gear up", "landing gear up"}},
	{Intent: "doors_closed", Phrases: []string{"Doors closed."}},
	{Intent: "request_taxi", Phrases: []string{"request taxi"}},
}

// valueSamples are crew orders with values as SAPI returns them for the
// grammar.
var valueSamples = []string{
	"turn left heading two seven zero",
	"heading zero niner zero",
	"right heading three six zero",
	"turn right zero niner zero",
	"climb to five thousand feet",
	"descend three thousand five hundred",
	"climb and maintain one zero thousand",
	"climb flight level one two zero",
	"descend to flight level eight zero",
	"flight level three five zero",
	"maintain two thousand",
}

// One document, one public root, unique rule ids, and every crew phrase,
// every value sample and every application phrase in it, with the
// callsign or without; what is recognised is parsed as each grammar alone.
func TestSRGSWith(t *testing.T) {
	g, err := SRGSWith(appCommands)
	if err != nil {
		t.Fatal(err)
	}
	doc := parseSRGS(t, g)
	if doc.root != "transmission" || strings.Count(g, "<grammar ") != 1 {
		t.Errorf("root %q, grammars %d", doc.root, strings.Count(g, "<grammar "))
	}
	seen := map[string]bool{}
	for _, id := range doc.ids {
		if seen[id] {
			t.Errorf("rule id %q twice", id)
		}
		seen[id] = true
	}
	if len(doc.ids) != 3 || !seen["transmission"] || !seen["callsign"] || !seen[MergedDigitRule] {
		t.Errorf("rules %v", doc.ids)
	}
	if doc.rules["transmission"].attrs["scope"] != "public" || doc.rules[MergedDigitRule].attrs["scope"] != "private" {
		t.Error("scopes")
	}

	check := func(text string) {
		t.Helper()
		w := grammar.Words(text)
		if !doc.accepts("transmission", w) {
			t.Errorf("merged grammar does not accept %q", text)
		}
		if !doc.accepts("transmission", append([]string{"unknown", "traffic"}, w...)) {
			t.Errorf("merged grammar does not accept %q after the callsign", text)
		}
	}
	for _, c := range Commands() {
		for _, p := range c.Phrases {
			check(p)
			if _, ok := grammar.Match(appCommands, strings.Join(grammar.Words(p), " ")); ok {
				t.Errorf("crew phrase %q matches an application command", p)
			}
			if r, ok := Parse(strings.Join(grammar.Words(p), " ")); !ok || r.Intent != c.Intent {
				t.Errorf("Parse(%q) = %+v, %v", p, r, ok)
			}
		}
	}
	for _, s := range valueSamples {
		check(s)
		if _, ok := Parse(s); !ok {
			t.Errorf("Parse(%q): no command", s)
		}
	}
	for _, c := range appCommands {
		for _, p := range c.Phrases {
			check(p)
			if i, ok := grammar.Match(appCommands, strings.Join(grammar.Words(p), " ")); !ok || i != c.Intent {
				t.Errorf("Match(%q) = %q, %v", p, i, ok)
			}
			if !strings.Contains(g, `<tag>out.intent="`+c.Intent+`";</tag>`) {
				t.Errorf("intent %q not tagged", c.Intent)
			}
		}
	}
	for _, s := range []string{"heading two seven", "gear", "climb", "flight level five", "gear up please"} {
		if doc.accepts("transmission", grammar.Words(s)) {
			t.Errorf("merged grammar accepts %q", s)
		}
	}
}

// The matcher reads SRGS as SAPI would: the crew grammar alone takes every
// crew sample and no application phrase.
func TestSRGSAloneMatcher(t *testing.T) {
	g, err := SRGS()
	if err != nil {
		t.Fatal(err)
	}
	doc := parseSRGS(t, g)
	for _, s := range valueSamples {
		if !doc.accepts("transmission", grammar.Words(s)) {
			t.Errorf("SRGS does not accept %q", s)
		}
	}
	for _, c := range appCommands {
		for _, p := range c.Phrases {
			if doc.accepts("transmission", grammar.Words(p)) {
				t.Errorf("SRGS accepts %q", p)
			}
		}
	}
}

func TestSRGSWithErrors(t *testing.T) {
	for _, extra := range [][]grammar.Command{
		nil,
		{{Intent: "bad intent", Phrases: []string{"gear up"}}},
		{{Intent: "gear_up"}},
		{{Intent: "gear_up", Phrases: []string{"..."}}},
		{{Intent: IntentGoAround, Phrases: []string{"go around now"}}},
		{{Intent: IntentHeading, Phrases: []string{"set heading"}}},
		{{Intent: "toga", Phrases: []string{"Go around!"}}},
	} {
		if g, err := SRGSWith(extra); err == nil {
			t.Errorf("SRGSWith(%v) = no error\n%s", extra, g)
		}
	}
}
