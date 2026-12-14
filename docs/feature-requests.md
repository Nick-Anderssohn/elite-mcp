# Feature requests from play, and where they fit

**Status:** slimmed on 2026-12-13. The first five rounds, recorded from 2026-12-05 to 2026-12-12, are built, but for what is listed under "Still open from earlier rounds". What they left out of the features that are built, with why, is in `docs/features.md`, and the decisions that still bind are in `docs/decisions.md`. The full record of those rounds, with what was checked for each request, is in git at `2ee39ee`. The sixth round is being planned and built, and is kept whole.

**Source:** the owner gave `docs/features.md` to the chat session they use while playing and asked what was missing, and later sessions reported from live use. Each request is restated here in general terms; nothing from a play session is recorded.

## Still open from earlier rounds

### Fifth round: trade and smuggling (2026-12-12), request 6: smuggling routes

Recorded and checked on 2026-12-12 (`docs/research/trade-and-smuggling.md`, "the report" below). Requests 1 to 5 of the round were built on 2026-12-13, as cycles 38 to 41.

**Findings about the requests' beliefs**, from the report's section 3: criminal factions do sell illegal goods openly, most likely on the ordinary market of their ports, and lawful factions' black markets buy them; black market presence did change, by a rule the update's notes give; "higher security pays more" is not a price rule in the shipped notes; no source ties a black market price to the galactic average; and a good a station does not list is a weak hint of illegality.

| # | Request | What was found | What it would need |
|---|---|---|---|
| 6 | **Later, smuggling routes:** pair criminal markets selling a commodity with lawful black markets nearby confirmed since the update, sorted by the security of the destination and the distance, with observed prices where they exist and every estimated price said to be one | **Spansh shows where illegal goods are sold openly:** stations of Anarchy factions list them in their ordinary market, with prices and stock. **Where they are banned** is `prohibited_commodities`. **Where black markets are** is a service whose data is mostly from before the update: near Sol, 10% of the stations reported since the update list one, against 35% of those reported in the month before it. **Frontier's notes give the new rule** by the system's security and the criminal factions in it, but leave "eligible" ports undefined and do not say whether two older rules, of faction states and of Powers, still hold. **No source but the player's own sales holds a black market price**, and **"higher security pays more" is not a price rule:** only the dev log before release said it, and the shipped notes speak of risk only. This collides with "Trade route planning" in `docs/features.md`, which is not planned (no best loop or multi-hop route), though one source paired with one buyer for one commodity is narrower. Joining the player's observed prices with a search crosses the boundary between the state side and the search side. | A decision on scope first. Then requests 2, 4 and 5, a systems search for security, the pairing by distance as the server's own join, and a rule from a source for any estimated price; no such rule is known yet (report, section 3). |

- **6:** not planned. It was left until requests 1 to 5 were built, and needs a decision on scope first.

### Fifth round: a doubt about `fines_and_bounties` (2026-12-12)

**Not checked:** a Galnet article of 2026-12-09, written as lore, says the Pilots' Federation reset every commander's criminal history. The update's notes do not say that the game reset anything. If it did, `fines_and_bounties` still counts the fines and bounties of lines written before the update, inside its look-back. The game's own wanted view would settle it.


## Sixth round: exobiology (2026-12-12)

**Status:** recorded on 2026-12-12. Not yet checked against Frontier's journal manual or the journal files. The owner's decision of 2026-12-12: it is planned as a set of its own after the run of the fifth round's plans.

**Source:** the same chat session of the owner's as the fifth round, relayed by the owner. As with the fifth round, the event and field names it gives are its own and are to be checked before anyone relies on them.

### The request

| # | Request | What is known so far | What it would need |
|---|---|---|---|
| 1 | **An exobiology log, `exobiology_log`:** from the `ScanOrganic` lines (scan types `Log`, `Sample` and `Analyse`) and `SellOrganicData`, per body each species, how far its scanning got (logged, one or two samples, analysed), and whether its data was sold and for how much (`Value`, `Bonus`). A body is named by resolving its system address and body id to a name from the `Scan`, `ApproachBody` and `Touchdown` lines. Arguments: a system or a body, both optional, and `unsold_only` | The reader decodes `ApproachBody`, `Touchdown` and `Liftoff` for the player's place, and no `ScanOrganic`, `SellOrganicData` or `Scan` line. `docs/features.md` lists "Unsold exploration and exobiology data" and "Bodies the player has scanned" among the data the game's files hold that no plan covers. The reference project's exobiology code fixed two bugs worth knowing (`docs/research/ed-mcp-journal-handling.md`, removed on 2026-12-13 and in git at `2ee39ee`; `docs/research/exobiology.md` holds what was checked since): a second sample counted as the first when its `Log` fell outside the window it read, and an unfinished sample left standing after the player started another species or died | Decoders for the organic lines, and for `Scan` or another line that names a body by its id; a ledger in `commander` kept across the look-back, with what a death or a sale does to unsold data checked against the game's rules first; a state tool; a journal check that counts the lines raw and through the reader |
| 2 | **A check by body:** given a list of body names, which species were already analysed on each, so that suggestions can skip repeats | The same ledger | An argument of the same tool, or a tool of its own: to be decided when planned |

### Addendum (2026-12-13)

The same session, relayed by the owner, added two things, and a third if Spansh has the data. As before, the event and field names are its own and are to be checked first.

| # | Request | What is known so far | What it would need |
|---|---|---|---|
| 3 | **The genera a body was mapped with:** read `SAASignalsFound`, which the game writes when the Detailed Surface Scanner maps a body, with the body's name, system address and body id and a list of genera (`Genuses`: `Genus`, `Genus_Localised`). Per body, the log gives the genera found by mapping beside the species logged, sampled or analysed, so a body mapped and never sampled still shows, with what is on it | `docs/research/journal-files.md` lists `SAASignalsFound` with `Signals[]` and `Genuses[{Genus, Genus_Localised}]`. The reader decodes no such line | A decoder for `SAASignalsFound`; the same ledger keeps the genera per body |
| 4 | **The check by body (request 2) says more:** for each body named, whether it was mapped, its genera if so, and which of those genera have a species analysed there | Requests 2 and 3 | Nothing beyond them |
| 5 | **A genus filter in `find_bodies`, if Spansh holds genera:** for example `genus: Stratum`, to find bodies other players have mapped as holding a genus, not only count biological signals | Spansh holds them: `docs/research/data-apis.md` (removed on 2026-12-13, in git at `2ee39ee`) lists `genuses` among the body search's searchable fields, and the spot-check (`docs/research/verification/data-apis.md`, likewise removed; `docs/research/exobiology.md`, section 6, holds the probes since) saw a body's genus list in an answer. The `genuses` filter itself is unverified, and so are Spansh's names for the genera and how complete its lists are | A read-only probe of the filter and of the names Spansh uses, before the plan pins anything; then a filter of `search` and the Spansh adapter, like the signal filter. The description of `find_bodies` has 2 of its 4,000 bytes left (`bodies_test.go`), so the plan must find room for the filter's words first |

**Room in the server instructions.** With plans 38 to 41 in, the instructions take 4,031 of the 4,089 characters they may have (`maxInstructionsChars` 4,090), so a new tool's words need room found first.
