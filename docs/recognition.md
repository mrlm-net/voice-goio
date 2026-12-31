---
title: Recognition
description: Pilot or controller speech in, intent tags out — SAPI on Windows, whisper on macOS and Linux, the fake backend for tests, and grammars of your own.
order: 14
section: guides
---

> `stt/sapi` is written but **has never run against a live engine**, and no current consumer uses it. See [Platform status](platform-status.md).

Recognition, on Windows:

```go
rec, err := sapi.New(sapi.Options{MinConfidence: 0.5})
rec.SetCallsigns(aircraftOnFrequency)   // on every roster change
rec.Start()                             // PTT pressed
rec.Stop()                              // PTT released
r := <-rec.Results()                    // exactly one result per cycle
switch r.Tags[voicegoio.TagIntent] { ... }
```

On macOS and Linux use `stt/whisper` (below), or `stt/fake` (typed input or a script) — the same interface.

## The dynamic callsign rule

Restricting recognition to the aircraft actually on frequency is worth more than any acoustic tuning. `SetCallsigns` clears and rebuilds the grammar's `callsign` rule, adding one word transition per phraseology variant, so a pilot may say "tree" or "three" for the same aircraft. `normalise.SpokenVariants(spoken)` gives every phraseology variant of a spoken callsign, for a recogniser's callsign list.

## Grammars of your own

The ATC grammar is the default, not the only one. An application listening for its own phrases (cockpit commands: "request taxi", "gear up", "doors closed") builds a grammar from them and hands it to SAPI; each phrase comes back as its intent. `grammar.Match` is the same matching for typed input and away from Windows.

```go
cmds := []grammar.Command{
    {Intent: "gear_up", Phrases: []string{"gear up", "landing gear up"}},
    {Intent: "doors_closed", Phrases: []string{"doors closed"}},
}
g, _ := grammar.Commands(cmds)
rec, err := sapi.New(sapi.Options{Grammar: g}) // r.Tags["intent"] == "gear_up"
intent, ok := grammar.Match(cmds, "Gear up")  // typed: "gear_up", true
```

With a recogniser that transcribes free text (`stt/whisper`), use `grammar.Find(cmds, whisper.Spoken(r.Text))`: the phrase may stand anywhere in what was said ("Prague Ground, OK-ABC, request taxi" is `request_taxi`), the longest phrase wins and a long word may be slightly misheard ("pushbak"). Realism first: a one-word phrase ("on", "zero") only when it is all that was said, at least one word of a phrase exact, and two intents matched equally well are not guessed.

`grammar.Words(s)` is the word split both use: lower case words, punctuation dropped, apostrophes kept (`"Doors closed."` is `doors`, `closed`).

A hand-written SRGS file works too (`Options.GrammarPath`): its public root rule must be `transmission`, its tags set `out.intent`, and a `callsign` rule is what `SetCallsigns` rebuilds.

## Crew commands

`grammar/crew` is one command set for talking to the other crew member, shared by an airliner copilot and a light-aircraft remote so both hear the same words the same way. Every source ends as text (whisper on the PC microphone, a tablet's audio recognised on the PC, SAPI, a typed line), and `crew.Parse(text)` is the one deterministic function from that text to an intent with typed values. What an intent does is the application's; the package has no ATC, checklist or callout tables.

```go
r, ok := crew.Parse(rec.Text) // "Turn left, heading 270."
// r.Intent == crew.IntentHeading, r.Heading == 270, r.Turn == crew.TurnLeft
r, ok = crew.Parse("climb to flight level one two zero")
// r.Intent == crew.IntentAltitude, r.FL == 120, r.AltitudeFt == 12000, r.Vertical == crew.VerticalClimb
```

| Intent | Phrases (English) |
|---|---|
| `my_controls` | my controls, I have (the) control(s), my aircraft/airplane, I'll take over, I take over, hand (it) back, give it back |
| `your_controls` | your controls, you have (the) control(s), your aircraft/airplane, take over, you take over, hand over, fly it for me, you fly |
| `go_around` | go around, going around |
| `autopilot_on` / `autopilot_off` | autopilot on/off, auto pilot on/off, AP on/off, engage autopilot, autopilot engage, disconnect autopilot, autopilot disconnect |
| `heading` | heading N, turn left/right heading N, left/right heading N, turn left/right N |
| `altitude` | altitude N, climb (to / and maintain) N, descend N, maintain N, flight level N |
| `level_off` | level off, level out (an altitude said with it is carried: "level off at five thousand") |
| `take_us_home` | take us home, take me home, fly us home, bring us home |
| `follow_route` | follow (the) route, fly the route, follow the flight plan, follow the magenta line |
| `next_waypoint` | next waypoint |

`Result` carries `Intent`, `Heading` (1–360), `Turn` (`left`, `right`), `AltitudeFt` (a multiple of 100, FL×100 for a flight level), `FL` and `Vertical` (`climb`, `descend`); a value not said is zero or empty. A fixed phrase wins over a value and keeps it ("go around, heading 270" is `go_around` with `Heading` 270); of a heading and an altitude, the first said is the intent and both are filled. `Result.Tags()` gives them as recognition tags.

Numbers are read as said or as whisper writes them: digit by digit ("two seven zero", "niner", "tree", "270", "2 7 0"), in thousands and hundreds ("five thousand", "three thousand five hundred", "one zero thousand", "thirty five hundred"), as cardinals ("ninety", "two seventy", "two hundred seventy"), with separators and units ("5,000 feet", "5000ft", "FL120", "FL 350"). The fixed phrases match as `grammar.Find` does (anywhere in the text, a long word slightly misheard, `grammar.Heard`'s accents and corrections: "adding two seven zero" is heading 270, "heading two seven zero correction two eight zero" is 280). Realism first, a value is never guessed: a heading or an altitude needs its number right after its word ("heading" alone, "we climb nicely today" are no command), and a value that cannot be is not taken: a heading of 0, above 360 or of four digits, "turn left thirty degrees" (a relative turn), an altitude under 100 ft, above 60,000 ft or not a multiple of 100 ("climb one two zero"), a flight level of one digit or above 600.

`crew.Commands()` is the fixed phrases as a plain `[]grammar.Command` for `grammar.Match`, `grammar.Find` and `grammar.Commands`. `crew.SRGS()` is a grammar for SAPI with the fixed phrases and the numeric slots in the phraseology's forms: a heading as three digits, an altitude in thousands and hundreds with optional feet, a flight level of two or three digits; it tags `intent`, `heading`, `turn`, `altitude`, `fl`, `vertical`. Cardinals ("ninety", "thirty five hundred") and numerals are `Parse`'s only. Pass the SAPI result's text to `Parse` as for every other source, so the values are checked one way. The grammar compiles in tests as XML; it has not been loaded in a live SAPI engine.

SAPI takes one grammar, so an application that recognises its own commands beside the crew orders merges them: `crew.SRGSWith(cmds)` (or `Lang.SRGSWith`) is one document with one root `transmission`, the optional `callsign` rule before it as in each grammar alone, and the crew orders and `cmds`' phrases as alternatives, each tagged with its intent. The crew's digit rule is `crew.MergedDigitRule` (`crew_digit`), so the document's rules are `transmission`, `callsign` and that one; `crew.SRGS()` is unchanged. `cmds` follows `grammar.Commands`' rules, and an intent that is a crew intent or a phrase that is a crew fixed phrase is an error, so a result is never both. Read the recognised text as before:

```go
g, err := crew.SRGSWith(appCommands)
rec, err := sapi.New(sapi.Options{Grammar: g})
// ...
if intent, ok := grammar.Match(appCommands, r.Text); ok {
	// the application's own command
} else if order, ok := crew.Parse(r.Text); ok {
	// a crew order with its values
}
```

Like `crew.SRGS()`, the merged grammar is checked in tests (XML, rule ids, every phrase accepted by an SRGS matcher), not yet in a live SAPI engine.

Languages are tables: `crew.For("en-US")` is the English `Lang` (`Parse`, `Commands`, `SRGS`), `crew.Languages()` the tags shipped, and the package-level functions are English. To add one, copy `grammar/crew/en.go` as `<tag>.go`, translate its phrases, value words and number words (digits, ones, teens, tens, hundred, thousand), set its `xml:lang`, and list it in `langs` in `crew.go`; the matching and the SRGS are the same code for every language. Only English ships.

## The controller side

For a game where the player is the controller, `grammar.Controller` recognises TWR, GND, approach and en-route instructions. Its intents are the traffic engine's clearance verbs, so they map to actions without a table:

| Intent | Said | `value` | Further tags |
|---|---|---|---|
| `startup` | "start up approved, QNH 1013" | | `qnh` |
| `pushback` | "pushback approved, facing west" | facing | |
| `pushstart` | "push back and start up approved" | facing | |
| `taxi` | "taxi to holding point A1 runway 24 via B A" | runway | `holding_point`, `stand`, `via` |
| `upto` | "taxi via B, up to A1" / "hold short of C" | taxiway | `via` |
| `hold` | "hold short of runway 12" / "of C" / "hold position" | runway or taxiway | |
| `cross` | "cross runway 12" | runway | |
| `handoff` | "contact tower 118.1" / "contact Praha Radar 127.125" / "contact approach" | frequency, if said | `station` |
| `lineup`, `lineupbehind` | "(behind the landing A320,) line up and wait runway 24" | runway | |
| `takeoff`, `land` | "runway 24 cleared for take-off, wind 240 degrees 8 knots" | runway | `wind` (`240/8`, `calm`) |
| `abort` | "stop immediately" / "cancel take-off clearance" | | |
| `goaround` | "go around" | | |
| `vacate` | "vacate left via L" | taxiway | `side` |
| `descend`, `climb` | "(when ready) descend (and maintain) flight level 80" / "climb 5000 feet" | level (`FL80`, `5000`; ends in zero) | `expedite`, `when_ready`, `qnh` |
| `heading` | "turn left heading 270" / "fly heading 090" / "continue present heading" | heading (001–360) | `turn` (`left`, `right`), `present` |
| `direct` | "proceed direct KENAG" (spelt, or one word as whisper writes it) | fix | |
| `speed` | "reduce speed 220 knots" / "maintain 160 knots" / "no speed restriction" | speed (three digits, ends in zero) | `adjust` (`reduce`, `increase`, `maintain`), `restriction` (`none`) |
| `approach` | "cleared (for the) ILS approach runway 27L" | runway | `approach_type` (`ils`, `rnav`, `rnp`, `visual`, `vor`, `localizer`, `ndb`, `gls`) |
| `squawk` | "squawk 4321" | code (four octal digits) | |
| `ident` | "squawk ident" | | |
| `report` | "report established" | `established` | |

A controller chains radar instructions: "turn left heading 220, descend 3000 feet, cleared ILS runway 24, report established" is `approach` 24, with the others as the tags `heading`, `level`, `speed`, `direct`, `squawk`, `report` and `ident` (and their own tags, such as `turn`). The intent is the first of approach, descend or climb, heading, direct, speed, squawk, ident, report. One of them said with a value that cannot be (a level not ending in zero, a squawk with an eight, a heading of 450) makes the whole transmission `say_again`: nothing is acted on half heard.

`say_again` and `standby` are recognised too. The callsign leads (or ends) the transmission and comes from the same dynamic rule.

```go
rec, err := sapi.New(sapi.Options{Grammar: grammar.Controller})
p := fake.NewControllerParser()        // the pure Go counterpart
r.UseControllerGrammar()               // a fake.Recognizer, roster kept
```

`voicecheck recog -grammar controller` runs `testdata/stt/controller.jsonl` through either backend.

## Whisper on macOS and Linux

`stt/whisper` runs whisper.cpp's `whisper-cli` once per push to talk cycle and tags its text with the same parser as `stt/fake`, so a `Recognition` is the same `{intent, callsign, value}` SAPI gives. The aircraft on frequency go into whisper's initial prompt. It is offline and needs no cgo.

```go
bin, _ := whisper.Install(ctx, "bin", nil)              // whisper.cpp's build (Windows, Linux), ours or Homebrew's (macOS)
model, _ := whisper.InstallModel(ctx, "bin", "base.en", nil)
rec, err := whisper.New(whisper.Options{Bin: bin, Model: model}) // Controller: true for the controller grammar
```

Recording uses winmm's waveIn on Windows (`WaveInRecorder`; `MicRecorder(device)` keeps the microphone open between presses with 300 ms of pre-roll, because a device can take up to a second to deliver its first sample: call `Recognizer.Warm` when the radio is switched on; `InputDevices` lists the microphones), `arecord` on Linux and sox's `rec` on macOS (`brew install sox`); `Options.Recorder` replaces it. `RecognizeFile` tags a 16 kHz WAV directly. `voicecheck whisper` installs both, and `voicecheck recog -backend whisper -bin … -model …` renders the corpus with the TTS and runs it through whisper; with `-mic [-device <name>]` you say each phrase (Enter to start and to stop) and the time from release to result is printed.

### Microphone calibration

For a settings panel with a level meter, an input gain and "too loud" / "too quiet" feedback, the Windows recorder (`WaveInRecorder`, what `MicRecorder` returns) is a `whisper.Calibrator`; `Recognizer.Calibrator()` returns it, `false` for a recorder without one (the command-line recorders on macOS and Linux). Every level is dBFS (0 is full scale); silence, no audio and a closed microphone read `LevelFloor` (-120).

```go
mic := whisper.MicRecorder(device)
rec, _ := whisper.New(whisper.Options{Bin: bin, Model: model, Recorder: mic})
rec.Warm()                    // the meter is live from here, no recording needed
cal, ok := rec.Calibrator()
peak, rms := cal.Level()      // the last ~100 ms, before gain
cal.SetGain(6)                // dB, clamped to -30..+30; 0 = untouched
cal.SetAutoGain(true)         // or: each take's peak to -3 dBFS, at most +24 dB
rec.Start(); rec.Stop()
if t, ok := cal.LastTake(); ok && t.Clipped { /* "too loud" */ }
rec.SetMinConfidence(0.7)     // stricter, at once
```

| API | Meaning |
| --- | --- |
| `Level() (peakDB, rmsDB float64)` | Peak and RMS of the last ~100 ms buffer, before gain; `LevelFloor` when the microphone is closed or has delivered nothing for 500 ms. Live while recording and, with `KeepOpen`, between presses after `Warm`. |
| `WaveInRecorder.OnLevel func(peakDB, rmsDB float64)` | The same per ~100 ms buffer, called from the capture goroutine (return quickly); set before `Warm`/`Start`. |
| `SetGain(db)`, `Gain()` | Gain applied to each take before the WAV for whisper is written, clamped to `MinGainDB`..`MaxGainDB` (-30..+30), NaN is 0. 0 (the default) writes the audio exactly as captured. A gain that would take the peak past `ClipDB` (-1 dBFS) goes through a soft limiter with its ceiling there: bent, never wrapped. |
| `SetAutoGain(on)`, `AutoGain()` | Instead of the fixed gain, each take's peak is brought to `AutoGainTargetDB` (-3 dBFS): boosted by at most `AutoGainMaxDB` (+24 dB), attenuated down to -30. A silent take is left alone. Off by default. |
| `LastTake() (Take, bool)` | The last take `Stop` wrote; `false` before the first. `PeakDB`/`RMSDB` as captured, `GainDB` applied, `OutPeakDB`/`OutRMSDB` as written, `Duration` (pre-roll included). `Clipped`: the captured peak or the peak after gain (before the limiter) reached `ClipDB`, or a sample hit full scale. `TooQuiet`: `OutRMSDB` below `QuietDB` (-50 dBFS, the whole take, pauses included). |
| `Recognizer.SetMinConfidence(v)`, `MinConfidence()` | `Options.MinConfidence` after `New`: below it a result is `say_again` (`low_confidence`); higher is stricter, 0 is the default 0.5. Applies to every result tagged from then on, one in flight included. |

All of these are safe for concurrent use, also during a recording.

## Deviations

The parser accepts the small deviations real pilots make and the near misses a recogniser hears, realism first: sound-alike words ("iden" for ident, "stand by", "wilko", "request push", "nier" for niner, "runway vacate"), "an" for "and" between taxiway letters, "made a, made a" for mayday (twice at least), and a callsign whose airline word is near one on frequency ("lafansa four echo kilo") or heard as two words ("speed bird"), confidence 0.85. The controller parser takes "clear to land" and "clear for takeoff" as the clearances. An accent is heard the way a controller hears it: "adding two seven zero" (heading), "rekvest" heard as "reckless" or "red west" before what is requested, "vilco", "USA Lines" for CSA Lines; each only before what it stands for, so the same word elsewhere is left as said. A flight level that cannot be ("one two one zero zero") is asked again. These rules are `grammar.Heard`, shared by the ATC parser and `grammar.Find` (an app's own commands), with a pilot's correction: what follows "correction" replaces what it corrects ("heading two seven zero, correction, two eight zero" is heading two eight zero). The measure is what a human controller would understand, however whisper spells it ("reguas descent", "this send three thousand", "to walk seven three two one"); the target is 90–95% of live transmissions. `testdata/stt/live-*.jsonl` keeps what whisper heard from real speakers, replayed by `TestLiveCorpus`. Values are still never guessed: a level that cannot be, a turn of zero degrees, a callsign two aircraft could share are asked again. The flight number, a value and a choice between two aircraft are never guessed: what a controller would query stays `say_again`.

## Expected readbacks

A controller knows the instruction just given, so a readback is half heard before it is said. `Recognizer.Expect(tags...)` (whisper) or `Parser.Expect` (stt/fake) passes the readbacks waited for, as tags (`intent`, `callsign`, `value`): a transmission that carries the expected value is that readback even when its callsign was lost or garbled ("yes niner lines one two three four, maintaining five thousand") or its keyword misheard (tag `expected=true`, confidence 0.85). Realism first: a readback heard clearly with another value is a readback error (`readback=mismatch`, `expected_value`), never corrected; another aircraft heard clearly is never taken for the expected one; two expectations that fit give no answer; the flight number never counts as the value; distress outranks. `Expect()` clears. Whisper's prompt is not changed, so it never writes what was expected instead of what was said. `voicecheck recog -expect` measures it.

Whisper reads the start of the audio as the continuation of its prompt and drops words the prompt ended with: with the callsigns last, the last aircraft on frequency lost its callsign at the start of every call. The callsigns now come first in the prompt.

## Distress and urgency

`MAYDAY` and `PAN PAN` are recognised by both backends and outrank every other intent, including `say_again`: a transmission containing "mayday" is a mayday whatever else is in it. The callsign is matched *anywhere* in the transmission, because a distress call puts the signal first, and it is reported confidently even when the aircraft is not on the roster — an aircraft in trouble may have just arrived on the frequency. `Tags[value]` carries the nature (`engine_failure`, `low_fuel`, `medical`, …) on a best effort basis; an unrecognised nature never downgrades the intent.

## Typing shortcuts

As a typing convenience, `stt/fake` also accepts the identifier and plain digits: `CSA1234 with you, 15000` and `DLH4EK request climb FL370` tag exactly as their spoken equivalents do. Speech never produces those forms, so nothing in the Windows backend has to cope with them.
