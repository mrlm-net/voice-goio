# Changelog

All notable changes to voice-goio, an offline ATC voice library. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[semantic versioning](https://semver.org/) with `voicegoio.go` as the
compatibility surface.

## [Unreleased]

## [0.30.1] - 2026-12-31

### Fixed
- `normalise`: a registration without its dash is spelled in the ICAO alphabet, as `SpokenCallsign` already did: `OKDBS, wind 270` → "oscar kilo delta bravo sierra, wind two seven zero" (was "okdbs"). The token needs a registration's shape (a nationality mark and letters to five characters, `CF`/`CG` + 3, or a US N-number such as `N12345`) and a callsign's place (first, after a comma or last; in all-capitals text only first). Radio words in capitals (`FINAL`, `SPEED`, `SEVEN`, `DELTA`, `CAVOK`, ...) are left alone. The short form `O-BS`/`OBS` stays "oscar bravo sierra".
- `normalise`: a lone letter after "holding point" or "information" is a designator: `holding point A` → "holding point alpha" (was "a"), `information A` → "information alpha".

## [0.30.0] - 2026-12-31

### Added
- `grammar/crew`: `crew.SRGSWith(extra)` and `Lang.SRGSWith(extra)`, one SAPI grammar for the crew orders and an application's own `[]grammar.Command` together (`sapi.Options.Grammar` takes one): a single root `transmission` with the optional `callsign` rule, the crew orders and the extra phrases as alternatives tagged with their intents, the crew digit rule namespaced as `crew.MergedDigitRule` (`crew_digit`). An extra intent that is a crew intent, or a phrase that is a crew fixed phrase, is an error. Recognised text is read as before: `grammar.Match(extra, text)`, otherwise `crew.Parse`. `crew.SRGS()` is unchanged.

## [0.29.0] - 2026-12-30

### Added
- `grammar/crew`: one crew command set for the copilot and the light-aircraft remote. `crew.Parse(text)` is the shared, deterministic text → `Result` for every source (whisper, a tablet recognised on the PC, SAPI, typed): `Intent` plus `Heading` (1–360), `Turn` (left/right), `AltitudeFt`, `FL`, `Vertical` (climb/descend); `Result.Tags()`.
- Intents: `my_controls`, `your_controls`, `go_around`, `autopilot_on`, `autopilot_off`, `heading`, `altitude`, `level_off`, `take_us_home`, `follow_route`, `next_waypoint`, with airliner MCC phrases and light-aircraft wording ("fly it for me", "take us home", "follow the route", "next waypoint").
- Numbers digit by digit ("two seven zero", "niner", "270"), in thousands and hundreds ("three thousand five hundred", "one zero thousand", "thirty five hundred"), cardinals ("two seventy"), "5,000 ft", "FL120"; `grammar.Heard` accents and corrections apply. Realism first: a value word without its number or a value that cannot be is no command.
- `crew.Commands()` (the fixed phrases for `grammar.Match`/`Find`/`Commands`) and `crew.SRGS()` (SAPI grammar with heading, altitude and flight level slots, not yet loaded in a live engine).
- Tables per language: `crew.For(tag)`, `crew.Languages()`, `Lang`; English ships, a language is one table file.

## [0.28.0] - 2026-12-12

### Added
- Microphone calibration in `stt/whisper`: `WaveInRecorder` is a `Calibrator` (`Recognizer.Calibrator()`). `Level()` gives the peak and RMS in dBFS of the last ~100 ms, live while recording and while the microphone is kept open after `Warm`; `OnLevel` reports each buffer; `LevelFloor` (-120) for silence or a closed microphone.
- Input gain: `SetGain`/`Gain` (dB, -30..+30, soft limited at -1 dBFS, never wrapped) and `SetAutoGain`/`AutoGain` (each take's peak to -3 dBFS, at most +24 dB), applied before the WAV for whisper is written. Zero values leave the audio untouched.
- Take report: `LastTake()` returns a `Take` with levels before and after gain and the flags `Clipped` (peak at or above -1 dBFS, or a full-scale sample) and `TooQuiet` (RMS below -50 dBFS).
- `Recognizer.SetMinConfidence` and `MinConfidence`: strictness changed after `New`, safe with a transcription under way.
- `internal/dsp`: `FloorDB`, `ToDB`, `Levels`, `LevelsInt16`, `Gain`.

## [0.27.0] - 2026-11-29

### Added
- Controller grammar: approach and en-route instructions. `descend` and `climb` (a level: "flight level eight zero" FL80, "five thousand" 5000; tags `expedite`, `when_ready`), `heading` ("turn left heading two seven zero", tag `turn`; "continue present heading", tag `present`), `direct` (a fix spelt, or one word as whisper writes it), `speed` ("reduce speed two two zero knots", tag `adjust`; "no speed restriction", tag `restriction=none`), `approach` ("cleared (for the) ILS / RNAV / visual approach runway two seven left", tag `approach_type`), `squawk`, `ident`, `report` ("report established"). The values are the pilot grammar's: a level ends in zero, "27L" is two seven left, the accent deviations apply ("this send", "adding", "walk").
- Chained radar instructions: the first in priority is the intent, the others come back as the tags `level`, `heading`, `speed`, `direct`, `squawk`, `report`, `ident`.
- `handoff` without a frequency ("contact approach") and with a named station ("contact Praha Radar one two seven decimal one two five", station `radar`).
- Controller corpus: 31 approach and en-route lines (62 in all).

### Changed
- Realism first: a radar instruction with a value that cannot be is say_again — a level not ending in zero, a heading outside 001–360, a speed not three digits ending in zero (steps of ten knots, PANS-ATM), a squawk that is not four octal digits.

## [0.26.0] - 2026-11-29

### Added
- Expected readbacks: `whisper.Recognizer.Expect` and `fake.Parser.Expect` take the readbacks the controller waits for; a garbled callsign or keyword with the expected value is that readback (`expected=true`, 0.85), a clear other value is a readback error (`readback=mismatch`, `expected_value`).
- `voicecheck recog -mic -keep <dir>`: save each live recording, to replay a real voice through another model with `-reuse -wav <dir>`.
- `voicecheck recog -expect` (readbacks told their instruction) and `-heard <file>` (what was said, heard and wanted per line, the live corpus format).
- A second live corpus, pilot and controller (`testdata/stt/live-cz2-*.jsonl`), with floors in `TestLiveCorpus`.

### Changed
- Whisper's prompt puts the callsigns first: whisper dropped a callsign the prompt ended with from the start of the call.
- More accent deviations: "walk" for squawk before a code, "free" for three and "den" for then (th said as f, d), "feedback" for pushback after request, "gulf" for golf, "calls/falls/toes on board" for souls, "onboard", "speed to five zero" (two five zero), "turn to zero degrees" (two zero), "decimal liner", "engine fare" and "low view" as natures, a short airline word missing a letter ("SA Lines").
- Controller: "approved" heard as "upper", "approach", "apollo", "up rules" after start-up or pushback; "line up and wind/win"; "hold short of taxi by/via" (taxiway); "pushback and start approved"; "stand by"; "stay again".

### Fixed
- "27L" from whisper is runway two seven left, not two seven lima.
- A level or altitude must end in zero: "level three two one" is asked again, not FL321; "passing" or "level" with no level is no check-in.
- Controller phrases joined from two words ("and wait") matched as one token.

## [0.25.0] - 2026-11-29

### Added
- `grammar.Heard`: the words of a transmission as a human hears them — the accent and near-miss rules of the ATC parser, shared — and a pilot's own correction ("heading two seven zero, correction, two eight zero" keeps two eight zero; a number corrects the number before it, words correct from where the same word was said).

### Changed
- `grammar.Find` reads the text through `Heard` first, so crew and radio calls get the accent tolerance ("reckless taxi", "red west pushback", "vilco") and corrections.
- `stt/fake` uses `grammar.Heard` (one set of rules); its parsers take corrections too.

## [0.24.0] - 2026-11-29

### Added
- `testdata/stt/live-cz-small.jsonl`: the same speaker on whisper small.en, replayed by `TestLiveCorpus`.

### Changed
- `stt/fake`: what a human controller understands is accepted, however whisper spells it (target 90–95% on live speech): "request" heard as any word of r within three letters of it ("reguas") or "red was", before what is requested; "this send", "this end" for descend/descent before a level; "establish"; "source on board"; "to walk" for squawk before the code; "the table" for decimal between digits; "to" for two after deviation; a short airline word two letters off with its name right ("ESN Lines"); the end of a compound airline word after a garbled start ("in bird" for Speedbird). Live: base.en 47 → 49 of 54 (90.7%), small.en 45 → 53 of 54 (98.1%).

### Fixed
- `stt/fake`: a pilot's taxi route reads one taxiway at a time, as the controller parser does: "via bravo alpha" is B A, not a taxiway BA.
- `stt/fake`: a deviation of zero degrees (a misheard number) is say_again.
- `voicecheck recog -mic`: the prompts end their line, so the output can be piped (`| Tee-Object`).

## [0.23.0] - 2026-11-29

### Added
- `testdata/stt/live-cz-base.jsonl` and `TestLiveCorpus`: what whisper heard from a real Czech speaker on a headset, replayed through the parser with a floor that only goes up.
- `voicecheck recog -reuse`: keep the WAVs already rendered, to compare models or engines on the same audio (piper renders differently each time).

### Changed
- `stt/fake`: accent deviations from the live run accepted, realism first, each only before what it stands for: "adding" for heading before a number; "reckless", "red west", "regular", "rex" for request before what is requested; "vilco" for wilco; "liner" for niner among digits; "this sent", "dissent", "resent" for descend before a level; a short airline word one letter off with its name right ("USA Lines", "CSM Lines" for CSA Lines). Live score 37 → 47 of 54.
- `stt/fake`: "flight level" with no possible level after it (more than three digits) is say_again, never a check-in.

## [0.22.1] - 2026-11-28

### Fixed
- `speaker`, `voicecheck`, `cmd/demo`: piper resolves models through the voice pool. A foreign voice now reads English with its espeak override (the accent swap); before, it read English as German or Czech, and whisper recognised half as much of it (Czech voice 12 → 25 of 54). The Polish and Spanish accent models, named apart from their files, are found at all.

### Added
- `voicecheck recog -voice model[#speaker]`: the corpus in one chosen voice.

## [0.22.0] - 2026-11-28

### Added
- `voicecheck recog -speakers N`: the corpus said in turn by N installed English voices and accents, with a per-voice summary.

### Changed
- `stt/fake`: more pilot deviations accepted, realism first: "nier" for niner, "runway vacate", "an" for "and" between taxiway letters, "smoking" as the smoke nature, an airline word heard as two words ("speed bird", confidence 0.85); the controller parser takes "clear to land" and "clear for takeoff".

## [0.21.1] - 2026-11-28

### Fixed
- `stt/fake`: "down to <level>", a common pilot deviation for "descending to", is a level readback; said with "flight level" it was tagged a check-in (#69).

## [0.21.0] - 2026-11-28

### Added
- `grammar.Find`: a command phrase anywhere in free text (station and callsign around it), longest first, long words slightly misheard accepted; a one-word phrase only as the whole text, a tie between intents not guessed (#66).

## [0.20.0] - 2026-11-28

### Added
- `stt/fake` (and so `stt/whisper`): small deviations pilots make and near misses a recogniser hears are accepted, realism first (#63). Sound-alike words map to the phraseology word ("iden"/"idon" ident, "stand by", "wilko", "requests", "request push" pushback, "approve", "soles"); "made a, made a" (said twice at least) is mayday; "for" is four in a run of digits after squawk. A callsign whose airline word is near one on frequency ("lafansa four echo kilo") is that aircraft at confidence 0.85, when every other word is exact and only one aircraft matches. The flight number, a value or a choice between two aircraft is never guessed. Mayday and pan pan are in whisper's default prompt; `Written` accepts "OK, ABC". `voicecheck recog` prints what was heard on a FAIL.
- `stt/whisper`: microphone recording on Windows through winmm's waveIn (`WaveInRecorder`, the default there), `InputDevices`, `MicRecorder(device)` that keeps the microphone open between presses with 300 ms of pre-roll, and `Recognizer.Warm` to open it before the first press (a wireless headset delivers its first sample 0.8 to 1.1 s after opening). `Recognizer.Close` closes a recorder that is an `io.Closer` (#61).
- `voicecheck recog -backend whisper -mic [-device <name>]`: say each phrase, Enter to start and to stop, with the time from release to result; the SAPI live run prints it too. `voicecheck devices` lists whisper's microphones.

### Fixed
- `stt/whisper`: a callsign whisper writes as its identifier ("DLH4EK", "CSA 1234", "OK-ABC") is recognised as the aircraft on frequency (`Written`); "15,000" is one number and "/" separates words. "ident" is in the default prompt (#59).
- `voicecheck recog`: a corpus line written with digits ("CSA1234 ident") is rendered as a pilot says it (normalised), not as piper reads the digits. Offline on Windows (whisper CPU, piper): pilot corpus 50–51/54 on base.en (was 39), controller 29/31.

## [0.19.0] - 2026-11-25

### Added
- `speaker`: `Utterance.Hooks` (`OnStart`, `OnDone`), told when a line starts playing and when it is done: played, stopped or dropped (not queued, stale, off the frequency, a synthesis error, Close). On every channel, chimes included; `OnDone` exactly once per utterance, after `OnStart` has returned. Each hook runs on its own goroutine, never under the speaker's locks, so a hook may call the speaker and a slow one delays no audio.
- `speaker`: `StopChannel(ch)` stops the intercom or the cabin PA: what it is saying fades out over `StopFade` (200 ms), the line being prepared and its queue are dropped (each `OnDone` called), the voice and the lane are free for the next line. The radio and its ATIS are never touched (false for `ChannelRadio`).
- `audio`: `Player.Stop(fade)` fades out what is playing and drops what is queued before it; what is played after it plays in full. On Windows the fade starts after the parts already at the device (0.1 to 0.2 s); with afplay (macOS) the line playing runs to its end.

Both are opt-in: without `Hooks` and `StopChannel` the speaker plays as before.

### Fixed
- `speaker`: `Close` returns once the speaker's loops have ended (at most 5 s), so nothing is logged or played after it.

## [0.18.3] - 2026-11-19

### Fixed
- `normalise`: the taxiway of an intersection right after "runway <rwy> at" is spelled as after "via", one or two capital letters with optional digits: "runway 10 at A" is "runway one zero at alpha", "at B2" "at bravo two" ("holding short", "line up", "cross" alike). "at" anywhere else stays a word ("wait at A", "at 5000 ft", "runway 24, at A") (#56).

## [0.18.2] - 2026-11-18

### Fixed
- `normalise`: the label after "stand" or "gate" is spelled, letters in the phonetic alphabet and digits one by one: a part with a digit ("H17-1", "1B", "FDX6") or one to four capital letters ("A", "I", "CRP"); words in any other case end the label ("Hel aim pt", "South Pen", "stand by"). A bare "A" or "I" is no longer the article or the pronoun, "FDX6" and "KAL1" no longer callsigns there (#54).

## [0.18.1] - 2026-11-15

### Fixed
- `stt/whisper`: `Install` on macOS fetches our whisper-cli builds (release `whisper-b5454`, arm64 with Metal, amd64); their SHA-256 are pinned.

## [0.18.0] - 2026-11-15

### Added
- `stt/whisper` ([#50](https://github.com/mrlm-net/voice-goio/issues/50)): recognition on macOS and Linux (and Windows) with whisper.cpp's `whisper-cli` as a subprocess, one run per push to talk cycle, its text tagged by the `stt/fake` parser (pilot or controller grammar) so the tags match SAPI's; the callsigns on frequency in its prompt. `Install` fetches whisper.cpp b5454 (Windows x64, Linux x64/arm64, SHA-256 pinned; on macOS our build or a Homebrew `whisper-cli`), `InstallModel` a ggml English model (SHA-1 checked). Recording with `arecord` (Linux) or sox `rec` (macOS), replaceable. `voicecheck whisper` installs, `voicecheck recog -backend whisper` runs a corpus. The `whisper-macos` workflow builds the macOS binaries (arm64, x86_64; architecture checked).

## [0.17.0] - 2026-11-15

### Added
- Controller-side grammar ([#48](https://github.com/mrlm-net/voice-goio/issues/48)): `grammar.Controller` recognises TWR and GND instructions (start-up, pushback, taxi, hold, cross, hand-off, line-up, take-off, abort, landing, go-around, vacate), its intents the traffic engine's clearance verbs, with runway, taxiway, frequency, wind, route, holding point and stand as tags. `fake.NewControllerParser` and `Recognizer.UseControllerGrammar` are its pure Go counterpart; `voicecheck recog -grammar controller` runs the new corpus `testdata/stt/controller.jsonl`.

## [0.16.4] - 2026-10-31

### Fixed
- tts/piper: on Windows piper starts without a console window; started from a windowless application, each start flashed one on screen.

## [0.16.3] - 2026-10-22

### Changed

- Docs: README is a landing page; its content lives on the docs site. New voicecheck page (every command, `pack` included). The speaker page covers one channel at a time, volume per channel (`SetGain`/`Gain`), speaking rate, `SayOnce` and `Pad`; voice assignment covers `AccentModels` and the `Pool` methods; recognition covers `grammar.Words`. Install lines use `@latest`.
- Docs: SPEC.md is now spec.md (URL /docs/spec).

## [0.16.2] - 2026-10-11

### Changed

- Website: the home page carries social metadata (Open Graph and Twitter card), so shared links show a title, description and preview image.

## [0.16.1] - 2026-10-11

### Changed

- Website: docs pages use the full width between the sidebar and the table of contents (no 52rem or 65ch cap on the main content), which looked poor on laptop screens.

## [0.16.0] - 2026-10-10

### Added

- `speaker.Speaker.SetGain(ch, gain)` and `Gain(ch)`: a volume per channel (radio, intercom, PA), 0 muted to 1 full, clamped. It applies at once to what is playing on the channel, chimes included (the next part sent to the device, about 0.1 s on Windows), and to the channel's player when it opens later. For a cockpit audio panel: the MyCrew app sets each channel from the aircraft's volume knob and receive key.
- `audio.Player.SetGain` and `Gain`: the player's volume, applied as the audio goes to the device; a session recording keeps the audio as given.

## [0.15.0] - 2026-10-09

### Added

- `speaker.Options.OneAtATime`: the radio, the intercom and the PA take turns. One utterance plays at a time and the others wait for it to end, never cutting it; among those waiting the radio goes first, then the intercom, then the PA, and the ATIS broadcast after them all. After a chime its lane keeps the floor a moment, so its PA or answer follows it. Off by default (each channel on its own, as before): the MyCrew app's player heard "too many voices at once".

## [0.14.0] - 2026-10-09

### Added

- `speaker.Utterance.Tempo`: how fast it is said against the voice's own pace (1 or 0 as the voice speaks, above 1 faster), kept within `MinTempo` (0.8) and `MaxTempo` (1.35); it scales the voice's `LengthScale`. For a busy frequency or an urgent call (#34).

## [0.13.1] - 2026-10-05

### Added

- voices: `Pool.AssignCrew(callsign)`, a crew's voice for the session with a cockpit's radio sound (#29). The pool keeps controller and crew voices apart while either side has one of its own left, so a crew never speaks in a controller's voice. The speaker gives every crew `AssignCrew`.

## [0.13.0] - 2026-10-05

### Added

- speaker: one controller, one voice on every frequency it works (#27). `Utterance.Controller` keys the voice by the person (simconnect #722): ground and tower worked by one controller sound like one person, with the radio sound of each call's `Position`.

### Fixed

- speaker: a racy order in `TestOneVoiceOneLine`.

## [0.12.1] - 2026-10-05

### Fixed

- speaker: one voice says one line at a time across channels. A captain talking to the cabin on the intercom no longer makes a PA at the same moment: a line in the same voice (same model and speaker) waits until that voice's current line ends. Different voices can still overlap, and chimes stay in order on their channel.

## [0.12.0] - 2026-10-04

### Added

- speaker: an output device per channel. `SetDeviceFor(ChannelRadio | ChannelIntercom | ChannelPA, id)` routes one channel; "" goes back to the main device (`SetDevice`), which stays the default. `State().DeviceFor` lists the channels routed elsewhere.
- speaker: a cabin PA channel. `SayPA(text, voice)` speaks on its own queue and player, in order with itself and independent of the intercom, so a PA and an intercom call can overlap. `Chime(ChimePA)` now plays on the PA. `Utterance.PA` queues on the PA too, and `Clip` renders a PA through the cabin chain.
- speaker: `PAChain`, a light cabin-speaker sound: band-limited to about 300 Hz–4 kHz, with two early reflections; no noise or squelch.

## [0.11.2] - 2026-10-04

### Added

- speaker: cabin chimes on the intercom, generated in code with no files. `Chime(ChimeCall | ChimePA | ChimeSeatbelt)` queues one in order with `SayIntercom`. `ChimeCall` is the two-tone call, `ChimePA` a single soft ding before a PA, `ChimeSeatbelt` the seat-belt bong. After a call chime the next intercom item waits a pickup (`PickupMin` + up to `PickupJitter`, 1.5–3 s). `Utterance.Chime` queues a chime the same way, `Clip` renders one, and `ChimePCM` / `ChimeRate` export the sound. A chime needs no voice model.

## [0.11.1] - 2026-10-04

### Fixed

- tts/piper: a text of several sentences is said whole. Piper writes each sentence's audio once it is computed, and the pause while it computes the next one is longer than the idle gap, so only the first sentence was returned (a passenger announcement cut after its first sentence). The text is now said a sentence at a time, joined with piper's 0.2 s sentence silence (#22).

## [0.11.0] - 2026-10-04

### Added

- voices: `InstallPack(ctx, pack, dir, progress)` downloads a pack's models, each checked against its SHA-256, resuming and skipping what is installed and valid; `Manifest.PackSize(pack)` its download size (core 714 MB, en 1031 MB, all 1542 MB); the manifest records every model's SHA-256 and `size`.
- tts/piper: `Install(ctx, dir, progress)` downloads piper 2023.11.14-2 for Windows (rhasspy/piper, MIT), checks its pinned SHA-256 and unzips it to dir/piper — the layout the speaker defaults to.

## [0.10.0] - 2026-10-04

### Added

- voices: `PackCore` ("core"), an installer's default: the English voices the pool mostly uses (en_GB-alan, en_GB-vctk, en_US-lessac, en_US-ryan) and one controller accent model per country (cs_CZ-jirka, de_DE-mls, fr_FR-mls, nl_NL-mls, pl_PL-mls, it_IT-riccardo, es_ES-mls): 11 models, 702 MB as a zip. "en" (15 models, 1.02 GB) and "all" (23, 1.52 GB) stay as optional downloads.

## [0.9.0] - 2026-10-04

### Changed

- speaker: the controller accents are opt-in, `Options.Accents` (off by default): English voices only unless asked, until the accent models are trained for English. `voices.AccentModels` lists them.

## [0.8.0] - 2026-10-04

### Added

- voices: voice packs (#17). `Manifest.Pack(name)`: `PackEnglish` ("en", every English model) and `PackAll` ("all", with the accent models); `Manifest.WritePack` zips a pack of the installed models with a manifest of just them, for an installer (unpacked into the voices folder). voicecheck: `download -pack en|all` and `pack -pack en|all -out file.zip`. Today: English 15 models, 1.02 GB; all 23, 1.52 GB.

## [0.7.1] - 2026-10-04

### Changed

- voices: every accent model (German thorsten and MLS, Dutch, Polish, French, Italian, Spanish) reads English through RP phonemes like the Czech one: the words as every English voice says them, the accent in the voice. At a German, Dutch or French airport the 20-speaker MLS models give every position an accent.

## [0.7.0] - 2026-10-04

### Changed

- voices: the Czech controller voice (cs_CZ-jirka-medium) reads English through RP phonemes (espeak en-gb-x-rp), the words pronounced as every English voice says them, a light Czech accent; assigned first at Czech airports (LK) again. More voices per country are added to the catalogue and assigned the same way.
- speaker: `Options.Exclude` leaves voices out; nothing is excluded by default (ExcludedVoice was).

## [0.6.0] - 2026-10-04

### Added

- speaker: the intercom (#11). `Utterance.Intercom` and `Speaker.SayIntercom(text, voice)`: the crew and the cabin speak without the radio chain (no band-pass, noise or squelch) and whatever the frequency followed, even with the radio off, on their own player queue (`IntercomKey`) one at a time with `IntercomGap` between; a change of frequency does not drop them. `Clip` of an intercom utterance is dry.
- speaker: `Utterance.Voice`, an explicit voice (model + speaker) that wins over the pool's pick, on the intercom and on the radio; its `Radio` left empty is the position's.
- voices: `Dir()`, the per-user models folder (`%LOCALAPPDATA%\voice-goio\voices` on Windows), `Installed(manifest, dir)`, the manifest's models present there, and `Model.Profile(speakerID)`, one of their voices as a `VoiceProfile`.
- grammar: `Commands`, an application's own SRGS grammar from phrases and intents ("gear up" → `gear_up`), and `Match`, the same matching for typed input; stt/sapi: `Options.Grammar` takes the grammar as text (`GrammarPath` still takes a file).

## [0.5.0] - 2026-10-04

### Added

- speaker: the radio, heard, as the simconnect airport map speaks it, for every application to share: `speaker.New`, `Set` (on/off and the one frequency followed), `Hear` an `Utterance`, `SetATIS` (or `Options.ATIS`) for the looping broadcast, `SayOnce`, `SetDevice`/`Devices`, `State`, `Clip`/`WAV` for a client playing on its own device. Voices per controller position with shifts and per crew, one call at a time with 1 to 5 s between, nothing said more than 60 s late, FAA or ICAO reading. The package doc lists the files that must sit beside the application (piper and the voice models) and what that means for packaging.
- voices: `Speaker.Gender` ("F", "M" or "") and `PoolOptions.FemaleShare`. A position gets a voice of its gender (the share of positions that get a female one, e.g. 1/9 for 1:8), the best of that gender in its accent tier, and any voice when none is free. The genders come from the sources: VCTK's 109 speakers from the corpus's own speaker-info.txt (version 0.92, Edinburgh DataShare), which also gives each speaker's accent in place of the round-robin placeholders (63 female, 46 male); lessac (Blizzard 2013 corpus page), alba (DataShare abstract) and ryan (RyanSpeech paper); hfc_male, hfc_female, northern_english_male and southern_english_female by their names. alan and joe stay without one: their sources do not say.

## [0.4.0] - 2026-10-02

### Changed

- License: new versions are under the Business Source License 1.1 instead of Apache-2.0. Non-commercial use (personal and hobby use, the flight-simulation community, education, research, non-profits) is allowed; commercial use, such as a paid add-on or product, a paid service or use inside a business, needs a separate licence. Each version becomes Apache-2.0 four years after it is published. Versions up to and including v0.3.1 stay under Apache-2.0.

### Fixed

- normalise: a lone A or I in a taxi route after "via" is the taxiway and is spelled: "via H, A" says "via hotel, alpha", not "via hotel, a".

## [0.3.1] - 2026-09-28

No Go API change: the types and functions are identical to 0.3.0. What changed
is one more recognised phrase, and the demo.

### Added

- `readback_continue`: "continue approach" is an instruction in its own right
  and its readback carries no number, so nothing matched it and a perfectly
  ordinary transmission came back as `say_again`. Applications switching on
  intent already need a default branch, so a new value is additive.

### Fixed

- The emergency demo had its geometry backwards, again. The emergency is the
  aircraft *behind*: number two at fifteen miles, five miles behind the one
  that already has a landing clearance at ten. The aircraft in front is sent
  around not because it is in the way at that moment, but because one that is
  slow to vacate would leave the runway occupied when the emergency arrives.
  The go-around now includes "fly runway heading", and the emergency aircraft
  checks in as ordinary traffic before anything goes wrong.
- Demo output folds at a fixed width with a hanging indent instead of wrapping
  at the window edge, which destroyed the alignment that makes a transcript
  readable at a glance.

## [0.3.0] - 2026-09-28

Everything that can be done before a Windows machine is involved. The two
Windows backends still have not run against hardware.

### Added

- `readback_clearance`: departure clearance readbacks, which SPEC.md 4.4 lists
  and which were missing from both the parser and the grammar. The squawk is
  the value, because it is the element a wrong readback most often turns on;
  the SID and the cleared level come back as secondary tags. It is tested
  before the altitude and squawk rules, since a clearance contains both.
- `Recognizer.SetInputFile`, `SetInputMicrophone` and `RecognizeFile` on the
  Windows backend, built on SAPI's `SpFileStream`. SPEC.md 4.5 wants one corpus
  validated against both backends, and without this the SAPI half needs a
  person saying every phrase into a headset.
  `voicecheck recog -backend sapi -wav <dir>` renders each phrase and feeds the
  file to the engine, so the corpus runs unattended.

### Fixed

- **Voice models downloaded into the working directory.** An empty
  `PoolOptions.Dir` resolved to a relative path, so `voicecheck download` wrote
  sixty megabytes of model into whatever directory it was run from — in
  testing, the source tree. The voices package and the piper backend now share
  one definition of the per-user data directory (`internal/userdir`) rather
  than each having their own idea of it.
- `piper.CheckFlags` could hang forever. It ran `--help` with no deadline, and
  a piper that cannot start does not fail, it hangs — which is exactly what the
  macOS build does on Apple Silicon. It now gives up after 20 seconds and says
  the binary is probably the wrong architecture.
- The emergency demo had its geometry backwards: an aircraft at eight miles
  final was described as being ahead of one already cleared to land, and then
  sent around for it. The cleared aircraft is now explicitly at ten miles, so
  the emergency really is ahead of it. The aftermath continues past the
  landing, through the fire service and the taxi to stand.

### Known blocker

piper still cannot be verified on an Apple Silicon Mac: the
`piper_macos_aarch64.tar.gz` asset of release 2023.11.14-2 contains an x86_64
binary, and under Rosetta it hangs producing no output at all. The Windows
binary is native on the target platform, so that verification moves to the
bring-up session.

## [0.2.0] - 2026-09-28

New public API — `voicegoio.TagReason` and the recording options on
`audio.Options` — so this is a minor bump rather than a patch. Nothing was
removed or changed shape, so upgrading from 0.1.2 needs no code changes.

### Added

- `voicegoio.TagReason` and the `ReasonNoCallsign` / `ReasonOffGrammar` /
  `ReasonLowConfidence` constants. When a transmission is not understood, the
  recogniser now says *how* it failed, and keeps the callsign when it has one.
  A `say_again` whose callsign was identified is now reported with 0.5
  confidence rather than 0, because it was partially recognised. Both backends
  set it.
- `audio.Options.RecordPath` records the whole frequency to one continuous WAV
  as it plays, and `audio.Options.Silent` accepts audio and plays nothing, so a
  render produces a file without shouting through the speakers for several
  minutes. `make demo-wav` renders every demo this way.
- Recognised `ident` / `squawk ident`, `request_deviation`
  ("request turn 20 degrees right due to weather"), and `report_souls`
  ("souls on board one four seven").
- `-mode emergency` is now two aircraft on one frequency and one runway: a
  mayday from one, a go-around for the other whose landing clearance is taken
  back, then souls on board and the landing. Three voices share the frequency.

### Changed

- A go-around is reported ahead of any readback inside it. "Going around,
  climb tree thousand" is a go-around, not an altitude readback: the aircraft
  is no longer doing what the controller last told it to.
- A transmission carrying a pressure alongside its primary instruction reports
  it as a secondary `qnh` tag instead of letting it compete to become the
  intent.

### Fixed

- **The macOS development backend spoke non-English languages.** Accent labels
  such as `en-CZ` and `en-DE` were mapped to Czech and German *language*
  voices, which phonemise English as Czech and German — mispronunciation, not
  an accent, and exactly what SPEC.md 4.3 forbids. Every voice that backend can
  select is now an English one, and a test enforces it. Native accents
  (en-GB, en-US, en-IE, en-AU, en-IN, en-ZA) are genuine and unaffected; the
  non-native ones are only real with piper.
- "I say again" was spoken "india say again": a lone capital I was treated as
  an identifier rather than as the pronoun.
- "descent to FL100" was not recognised as a descent readback, so a
  transmission carrying a QNH as well was filed as a QNH readback.
- A check-in that gave its level before the phrase identifying it
  ("BAW123 15000 with you") lost the level.

## [0.1.2] - 2026-09-28

No API change. Found by driving the live harness by hand.

### Added

- `ident` and `squawk ident` are recognised as an instruction in their own
  right, in the Go parser, in `grammar/atc.grxml` so the Windows backend
  agrees, and in the demo's canned controller.
- `stt/fake` accepts the identifier and plain digits as a typing convenience:
  `CSA1234 with you, 15000` and `DLH4EK request climb FL370` tag exactly as
  their spoken equivalents do. Speech never produces those forms, so no
  grammar rule was widened and the Windows backend is unaffected.

### Fixed

- A single-token callsign could never be matched. `matchCallsign` only tried
  windows of two or more tokens, because every spoken callsign is several
  words, so `CSA1234` failed regardless of what the roster held. The window
  now goes down to one token, and the roster registers the identifier itself
  alongside every spoken variant.
- The digit reader only understood number words, so a check-in written with
  digits lost its level.

The recognition corpus is now 41 phrases, all tagged exactly.

## [0.1.1] - 2026-09-28

Toolchain and CI only; no change to the library itself. **Use this rather than
v0.1.0**, whose workflow was misconfigured.

### Changed

- Requires Go 1.27 or newer, up from 1.24. The `go` directive is a floor on
  the consumer's toolchain, so this is a narrowing, taken because the library
  is developed and tested on 1.27 and CI was previously exercising a toolchain
  nobody runs.

### Fixed

- The race step ran with `CGO_ENABLED=0`, which the race detector cannot do,
  so it never ran at all. It now opts back into cgo for that one step; the
  shipped build is still `CGO_ENABLED=0` everywhere.
- On Windows the checkout converted the tree to CRLF and `gofmt -l` then
  reported every file as unformatted. A `.gitattributes` pins the working tree
  to LF on all platforms.
- `make release-check` builds, vets, tests and cross-compiles a clean clone of
  `HEAD`. This is the check that a file is in the repository rather than only
  on the developer's disk — an over-broad `.gitignore` pattern had excluded
  `internal/wav` from the first release commit, which built locally and failed
  every CI job on a fresh checkout.

## [0.1.0] - 2026-09-28

First tagged release. The platform-independent half of SPEC.md is complete and
tested; the Windows backends are written and cross-compile on every commit but
have not yet run against real hardware. Enough to integrate against, not yet
enough to fly with.

### Added

- **Public API** (`voicegoio.go`) — `TTS`, `STT`, `Player` and `Normaliser`
  interfaces plus the value types. Nothing in the root package imports a
  subpackage, so the application can compile against the API before a given
  backend exists.
- **Normaliser** (`normalise/`) — application tokens to spoken form under ICAO
  or FAA phraseology: callsigns via an embedded telephony table, flight levels,
  headings, runways, taxi routes, squawks, QNH (with hPa to inHg conversion),
  frequencies and altitudes. Also emergency signals, METAR/ATIS shorthand, and
  the punctuation that becomes prosody: pauses after a callsign, between taxi
  route elements, after a distress signal, and between an information unit and
  the instruction that follows it.
- **Radio chain** (`audio/radio/`, `internal/dsp/`) — band pass, presence EQ,
  compressor, soft clip, loudness normalisation under a soft ceiling, noise
  floor, squelch bursts, dropouts and sample rate conversion. Five profiles
  (`tower`, `ground`, `approach`, `center`, `atis`) in an editable
  `radio.json`.
- **Playback** (`audio/`) — per-frequency queues with `Started`/`Finished`
  events. `winmm` through `syscall` on Windows with device selection, `afplay`
  on macOS, WAV files elsewhere and on demand anywhere.
- **TTS** — `tts/piper` (a pool of warm sidecars, JSON lines in, raw PCM out,
  LRU eviction, sentinel-based utterance framing), `tts/say` (macOS
  development backend, real accents with nothing to download) and `tts/fake`
  (deterministic, for CI). `tts.Open` picks the best available.
- **Recognition** — `stt/fake` with a tag parser that mirrors
  `grammar/atc.grxml`, driven from stdin or a JSON-lines script;
  `stt/sapi` for Windows, built on raw COM vtable calls with no cgo, no
  automation layer and no event sink.
- **Voice pool** (`voices/`) — 23 models covering 23 accents and 1145
  assignable voices, region-weighted deterministic assignment that keeps a
  controller's voice stable for a session and unique within an airport, a
  resumable sha256-verified downloader, the espeak swap trick for non-native
  controllers, and a fixed machine voice for the ATIS.
- **Tools** — `cmd/voicecheck` (synth, audit, recog, devices, voices,
  download) and `cmd/demo` with six modes, of which `-mode arrival` runs a
  complete arrival across four positions and four frequencies.
- **CI** — macOS, Windows and Linux; `gofmt`, `go vet`, tests and race;
  cross builds for all three platforms plus the `commercial` build tag; a
  guard proving `go.mod` is empty and nothing outside the standard library is
  reachable; and both quality bars enforced.

### Known limitations

- `stt/sapi` has never run against a live speech engine. Struct layouts are
  pinned by a test that runs on `windows-latest` in CI and every failure path
  returns a typed error, but bring-up is still ahead.
- `tts/piper` has only run against `testdata/fakepiper`, which speaks the same
  protocol. Utterance framing and whether the shipped binary accepts
  `length_scale` per JSON line are the two things to verify first
  (`piper.CheckFlags` reports the latter).
- Speaker-level audit flags in `voices.json` are unset rather than fabricated,
  so multi-speaker models are only assignable with
  `PoolOptions.AllowUnaudited` until someone has listened to them.

### Deviations from SPEC.md

- The radio chain levels the speech before adding noise and squelch, and
  targets RMS under a soft ceiling rather than a peak. Peak normalisation
  leaves speech around −20 dBFS RMS and sounding distant.
- ICAO frequency digits follow the phraseology digit table (`four fife`)
  rather than §4.1's frequency row (`four five`), which contradicts it.

Both are documented with their reasoning in the README.
