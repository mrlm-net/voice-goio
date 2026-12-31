---
title: Phraseology and Prosody
description: How the normaliser turns written ATC text into spoken ICAO or FAA phraseology, with the pauses in the right places.
order: 15
section: guides
---

`normalise` converts ATC message text written the way the application holds it into what a controller says:

`BAW123 climb FL350` → `Speedbird one two tree, climb flight level tree fife zero`

It covers ICAO and FAA phraseology (`voicegoio.ICAO`, `voicegoio.FAA`), emergency signals, METAR shorthand and the pauses.

## Pauses are the normaliser's job

Both piper (through espeak) and macOS `say` take their pauses from punctuation, so inserting commas at semantic boundaries is the only lever there is. The normaliser adds one after a callsign, between the elements of a taxi route (`TWY A3 and B` → "taxiway alpha tree, bravo"), after a distress signal, and between an information unit and the instruction that follows it. That last rule keys off having just finished a keyword group rather than off the verb alone, which is what stops `radar contact` becoming "radar, contact".

## Callsigns and registrations

An airline callsign reads as its telephony designator and the flight number digit by digit, written either way: `AUA451` and `Austrian 451` → "Austrian four fife one", `DLH4EK` → "Lufthansa four echo kilo".

A registration is spelled in the ICAO alphabet. With its dash (`OK-DBS`, `D-EFGH`) it is spelled anywhere. Without the dash (`OKDBS`) it has to look like one and stand where a callsign stands:

- the shape: a nationality mark and letters to five characters (`OKDBS`, `OEABC`, `DEFGH`, `GABCD`, `9HABC`), Canada's `CF`/`CG` and three letters, or a US N-number (`N12345`, `N123AB`);
- the place: the first token, after a comma or the last token (`Innsbruck Tower, OKDBS`, `cleared to land, OKDBS`). In text written all in capitals only the first token, because there every word is a capital word.

So `OKDBS, wind 270` → "oscar kilo delta bravo sierra, wind two seven zero", while `CLEARED TO LAND, FINAL`, `REDUCE SPEED, SEVEN`, `Hold short of DELTA` and `cleared to land OKDBS now` keep their words. The spelling alphabet, the acronyms, METAR words and a short list of radio words (`FINAL`, `SPEED`, `SEVEN`, ...) are never registrations. An N-number has digits and is spelled anywhere.

The short form, first character and the last two, is spelled as written: `O-BS` and `OBS` → "oscar bravo sierra". A capital group of up to four characters is spelled anyway.

## Designators after "holding point" and "information"

A lone capital letter there is a taxiway or the ATIS letter, not the article or the pronoun: `holding point A` → "holding point alpha", `holding point A1` → "holding point alpha one", `information A` → "information alpha". Taxiways after `TWY`/`taxiway`, `via`, `runway 24 at` and stands after `stand`/`gate` are spelled the same way. The alphabet words are those of the normaliser's table, spelled "alpha" and "juliett".

## Emergencies

The library pronounces what the application writes and does not rewrite phraseology, so the application sends the real thing — `MAYDAY MAYDAY MAYDAY` or `PAN PAN, PAN PAN, PAN PAN`. It does know that "mayday" is a one-word signal and "pan pan" a two-word one, so the pauses land between the repeats instead of inside them.

## METAR shorthand and the ATIS

The normaliser speaks METAR shorthand, so a broadcast can be written the way the application already holds it — `BKN020` → "broken two thousand", `10KM BR` → "one zero kilometres mist", `NOSIG` → "no significant change".

## Digits

ICAO speaks 5 as "fife", as the `FL350` and `SQK 4321` examples do, and the frequency `127.45` reads `one two seven decimal four fife`. The historic [design spec](spec.md) §4.1 shows "five" there, contradicting its own digit table; the digit table wins. See [Design notes](design-notes.md).
