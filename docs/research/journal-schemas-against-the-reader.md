# The journal reader, and the plans of cycle 30, held against the community's journal schemas

Investigation of 2026-12-11, read-only, by two agents, with the main findings checked again by the session that started them. Code: `feat/searches` at commit `8264732`. Schemas: `jixxed/ed-journal-schemas` (https://github.com/jixxed/ed-journal-schemas) at commit `128c100`. How far those schemas can be relied on is in `journal-schema-comparison.md`: a key's name, its place and its JSON type are reliable; a `required` list, a description text and an example are not.

Every value below is a key name, a JSON type name, a count, or a game code the schemas give as an example. The journal folder was not opened for this report; the counts of this PC's lines are those the comparison of the same day had already made, by key name.

## The question

The schemas matched every line this PC has written. So they cannot show a fault on those lines; the server's own journal checks already do that. What they can show is what those checks cannot: **a shape of a line this PC has never written, and a key the reader looks for that the game never writes under that name or in that place.**

## Verdict

Nothing found makes the server wrong on what this PC writes today.

- Of the 547 key paths the decoders read, 540 are in the schemas under exactly that name, at that place, with a JSON type the Go type takes. The other 7 are read through a struct two shapes share, and their absence harms nothing.
- All 70 events of the decoder table have a schema under their own name, and so have the four side files (`ModulesInfo.json` under `ModuleInfo`). No type the reader cannot take was found. No decoder depends on a key update 4.5.0.0 removed.
- Four small changes of one kind are worth making (findings 1 to 4). One is the owner's call (5). One question can only be settled in the game (6). The rest are watch items.

## Findings

### 1 to 4. A display text the game writes beside a symbol is not read

Where the game writes a value as a symbol of the form `$…;`, it writes a `_Localised` twin beside it with the text a player sees. The reader already prefers the twin for a system's government and security (`localised`, `internal/journal/politics.go`). In four places it reads the plain key alone, so an answer would show the symbol.

| # | Line and key | Twin the schemas show | Where the reader reads the plain key | What a user would see |
|---|---|---|---|---|
| 1 | `Docked`, `Location`, `Undocked`: `StationName` | `StationName_Localised`, at the top level of all three (`CarrierJump`, `Embark`, `Disembark`, `StoredShips` and `StoredModules` have no such twin) | `internal/journal/events.go` (`Docked`, the `station` struct of `Location`, `Undocked`) | `commander_status.station` as a symbol; the same symbol as `origin_station` of a mission taken there and as the station of anything stored there in `stored_ships` and `stored_modules` |
| 2 | `Missions`: `Active[].Name`, and the same in `Failed[]` and `Complete[]` | `Name_Localised` in all three lists | `internal/journal/missions.go` | in `missions`, a row known only from the login's list is named by its code though the line holds its title; the tool's sentence on `name` ("the code when there is no title") is then untrue of that row |
| 3 | `Location`, `FSDJump`, `CarrierJump`: `Conflicts[].Faction1.Stake` and `Faction2.Stake` | `Stake_Localised` on both sides | `internal/journal/politics.go` (`rawSide`) | `current_system_politics` gives `stake` as a symbol |
| 4 | `Loadout`: `Modules[].Engineering.Modifiers[].ValueStr`; `EngineerCraft`: `Modifiers[].ValueStr` | `ValueStr_Localised` in both | `internal/journal/modules.go` (`rawModifier`) | `ship_loadout` gives `value_text` as a symbol |

**Evidence:** key names and places, the reliable part of the schemas. Each was confirmed by running a hand-written line through the decoders and `commander.State`, in a throwaway test that was removed.

**This PC has written none of the four twins.** By the comparison's key counts: none of the 244 `Docked`, `Location` and `Undocked` lines that hold a `StationName` holds `StationName_Localised`; of the 93 conflicts on `Location` and `FSDJump` lines whose first side holds a `Stake`, no side holds `Stake_Localised`; no entry of a `Missions` list holds `Name_Localised`; and no modifier holds a `ValueStr` at all. So these are faults waiting for a line this PC has not met, such as, by the schema's own example, a station whose name the game writes as a colonisation ship's symbol. `docs/research/powerplay-and-reputation.md` had already recorded that EDDI reads `Stake_Localised` first.

**The change:** read the twin by the rule `localised` already is, and show its text where an answer shows the value. For the mission, the twin becomes the title of a mission known only from the list. The planning of the change found that the twin cannot take the plain value's place in the reader, as it does for a government, which nothing compares. A station's name is compared with keys that have no twin: `NewDestinationStation` of `MissionRedirected` with a mission's origin (`heldMissions.redirect`), and the name of a `Disembark` with the station held (`setStation`); it is kept by market id from eight kinds of line, of which three have a twin (`nameStations`); and the loadout replay compares `ValueStr` of an `EngineerCraft` line with the next `Loadout` line's (`sameValues`). So the display text is given beside the plain value, which stays what the server holds and compares.

**Why no check catches them:** no journal check compares a station's name, a mission's name or a stake with anything, the loadout replay compares through the same decoder on both sides, and no builder of `journaltest` writes a twin.

### 5. One engineer entry with no id drops the whole login list (the owner's call)

`internal/journal/engineers.go` refuses an entry of `EngineerProgress.Engineers[]` with no `EngineerID`, and the line is then dropped; a unit test holds that, so it is the design. The schema requires no key of an entry, and its descriptions say a key may be missing for an Odyssey engineer when the game runs in Horizons mode. **The evidence is weak:** a `required` list and description texts, the two parts the comparison found unreliable. Every journal file of this PC is of the Odyssey client. If the game does write such an entry, the list of that login is never applied in that mode. The change would be to skip and count such an entry and keep the list.

### 6. Not settled: the vessel of `LaunchVessel`

The schemas have an event `LaunchVessel` (`VesselType`, `Loadout`, `ID`, `PlayerControlled`), a deployable vessel that is neither an SRV nor a fighter by its event. The vessel rule of `gamedata` takes every code it does not know for a ship, and a `Loadout` line is applied with no vessel rule. What a login or a `Loadout` line names while the player is aboard such a vessel is in no schema. If the game names the vessel there, `commander_status` and `ship_loadout` would show it as the ship flown and the cargo held would be dropped as at a change of ship. One login aboard such a vessel settles it, and `TestLiveVessels` would then fail on this PC.

### Watch items

- **Events with no decoder row whose keys touch a kept state.** `ClearSavedGame` and `NewCommander`: a commander that is reset would keep the pledge, the voucher ledger and the stored lists. `EngineerLegacyConvert`: a fitted module's engineering changes with no row. Six Powerplay lines that each hold a `Power` (`PowerplayCollect`, `PowerplayDeliver`, `PowerplayFastTrack`, `PowerplaySalary`, `PowerplayVote`, `PowerplayVoucher`): a commander whose only Powerplay lines in reach are these is answered as not pledged; the tool names the six lines it does read, so its text is true. `ClearImpound`, `ShipyardBankDeposit`, `DropshipDeploy`, `CarrierLocation`: their keys name a ship, a market or a place, and what they mean for the kept states is not settled. None of these is asserted as a rule of the game.
- **No drift:** no event without a row carries a material count, a mission's end, a pilot rank, engineer progress or a system's politics. The cargo, the credits and the legal state are not built from changes.
- **`Bounty.Rewards[].Faction_Localised`**, added by the schemas' newest commit, shows that a reward's faction can be a symbol. `voucherFaction` takes off the form `$faction_X;` only; the schemas show no example of another form.
- **Read and absent from the schemas, harmless:** `ShipyardSwap.SellShipID` (the schema of a swap has no selling key; the sold form of a swap comes from Frontier's manual alone), `Promotion.CQC`, and five keys of a remote ship read on a ship that is here through the struct both lists share.
- **A `Bounty` line with neither `Rewards` nor `Reward` is dropped.** Weak, a `required` list only, and a dropped line is counted and warned of.
- **Tool texts:** none that the reliable part of the schemas contradicts, the sentence of finding 2 apart.
- **The builders of `journaltest`:** 75 of 80 default lines write only keys the schemas have. The others write a key no decoder reads, the sold form of `ShipyardSwap` apart.

### Not covered

The game's words (the schemas have no enumerated values); `internal/searchtools`; multicrew, whose two keys are decoded on the place lines and used by no rule; whether `ModuleStore` ever writes `ReplacementItem`, of which this PC holds no line.

## The plans of cycle 30 against the schemas

The seven plans other than the one for fines and bounties were held against the schemas the same day. Every event and key they name is in the schemas at the place and with the type they say. One finding changed a plan, and it came from a description text that the journal's documentation confirms word for word:

- **A passenger cabin's `AmmoInClip` is its number of places.** The journal's documentation, on the `Loadout` line (https://elite-journal.readthedocs.io/en/latest/Startup.html, read on 2026-12-11): "(For a passenger cabin, AmmoInClip holds the number of places in the cabin)". No ship of this PC has a cabin, so no line of it shows this. A tool that shows `AmmoInClip` as ammunition must leave a cabin out; the module table holds every passenger cabin under one kind.
- A signal line (`FSSSignalDiscovered`) can, by the schema's `required` list, lack its `SignalType`; weak, but a rule that keeps carriers' names out must also hold for a line with no type.
- The schemas neither confirm nor refute that a Power conflict zone's line names no Powers: `SpawningPower` and `OpposingPower` are keys of the event itself, and this PC holds them on signal sources alone.
- A cargo item also has a `MissionID`; no key of a cargo item marks a Powerplay good.

## How it was done

A table of every key path each decoder reads was written by hand from the decoders, with the Go kind and whether the decoder requires the key, and checked by script against all 190 `json` tags of the reader. A script compared it with the schemas: the key at that path with its exact name and case, and its JSON type against the Go kind. A second listed, for each decoded event, the schema keys the decoder does not read, which is where the twins came from. A third scanned the 204 event schemas with no decoder row for keys of the kept states. The descriptions and schema texts of the fifteen state tools were read against the schemas.
