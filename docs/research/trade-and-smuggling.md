# Trade, markets and smuggling: what the journal and Spansh hold

**Research:** 2026-12-12, for the fifth round of requests (`docs/feature-requests.md`, "Fifth round: trade and smuggling", in git at `2ee39ee`). The Spansh calls were made between 04:35 and 04:43 UTC on 2026-12-13, which was still 2026-12-12 on the build PC.
**Status:** the journal part and the Spansh part are measurements. The game-rules part (section 3) rests on sources that are labelled one by one. No spot-check has been made of this report.

**Three parts:**

1. **The journal files on the build PC**, read-only: event names, key names, JSON types, counts, game versions and the game's closed vocabularies (security, government, station type, service codes). Nothing else was printed or kept. Also Frontier's journal manual and the community's journal schemas.
2. **Spansh**: 51 read-only calls, with `User-Agent: mcp-research/0.1`, using only public names and names Spansh returned.
3. **The game's rules** for criminal markets, black markets and illegal goods, from Frontier's notes and from community sources.

Every figure is labelled **VERIFIED** (counted in the files, seen in an answer, or read in a named source) or **INFERRED**.

## 1. The journal

### 1.1 What was read

- **41 journal files:** 32 of the game version 4.4.2.1 (24,429 lines) and 9 of 4.5.0.0 (3,284 lines). No line was unparseable. The oldest trade line is 28 files back from the newest. VERIFIED.
- **Frontier's journal manual v38**, at `https://hosting.zaonce.net/community/journal/v38/Journal_Manual_v38.pdf`, whose changelog ends at May 2026. A v39 at the same address pattern answered 404 on 2026-12-12. The community mirror, elite-journal.readthedocs.io, ends at v37 (May 2023) and has the same text for the trade lines. VERIFIED.
- **The community's journal schemas**, `jixxed/ed-journal-schemas`, at commit `128c100eff4dfbf414e921784744348ecf8cdd25`. VERIFIED.

### 1.2 `MarketBuy` and `MarketSell`

| Event | 4.4.2.1 | 4.5.0.0 |
|---|---:|---:|
| `MarketBuy` | 2 | 2 |
| `MarketSell` | 4 | 6 |

| Event | Key | Type | Lines (4.4.2.1 / 4.5.0.0) |
|---|---|---|---|
| both | `timestamp`, `event`, `Type` | string | every line |
| both | `MarketID`, `Count` | integer | every line |
| `MarketBuy` | `BuyPrice`, `TotalCost` | integer | 2 / 2 |
| `MarketBuy` | `Type_Localised` | string | 2 / 2 |
| `MarketSell` | `SellPrice`, `TotalSale`, `AvgPricePaid` | integer | 4 / 6 |
| `MarketSell` | `Type_Localised` | string | 3 / 5 |
| `MarketSell` | `StolenGoods` | boolean | 0 / 4 |
| `MarketSell` | `IllegalGoods` | boolean | 0 / 1 |
| `MarketSell` | `BlackMarket` | boolean | 0 / 1 |

All VERIFIED. Further:

- **The three flags of `MarketSell` are written only when true.** None was ever false. An absent flag means false or not said. VERIFIED.
- **`Type`** is a lowercase code on all 14 lines, never the `$..._name;` form. `Type_Localised` is on 12 of 14. VERIFIED.
- **`AvgPricePaid` is 0 on 7 of 10 sales.** 4 of those were of stolen goods. For the other 3 an earlier `CollectCargo` names the same `Type`, so 0 most likely means the goods were not bought. VERIFIED for the counts, INFERRED for the meaning.
- **`TotalSale` equals `SellPrice` × `Count`** on 10 of 10 lines, and `TotalCost` equals `BuyPrice` × `Count` on 4 of 4. VERIFIED.

**Manual, schemas and real lines:**

| | Manual v38 (§7.5, §7.6, §8.17) | Schemas at `128c100` | Real lines |
|---|---|---|---|
| `MarketBuy` | `MarketID`, `Type`, `Count`, `BuyPrice`, `TotalCost` | the same and `Type_Localised` | as the schemas |
| `MarketSell` | `MarketID`, `Type`, `Count`, `SellPrice`, `TotalSale`, `AvgPricePaid`; `IllegalGoods`, `StolenGoods` and `BlackMarket` "not always present" | the same and `Type_Localised`; the flags boolean | as the schemas |
| `Market` line | `MarketID`, `StationName`, `StarSystem` | and `StationName_Localised`, `StationType`, `CarrierDockingAccess` | 23 of 23 have `MarketID`, `StationName`, `StationType`, `StarSystem` |
| `Market.json` items | `id`, `Name`, `Category`, `BuyPrice`, `SellPrice`, `MeanPrice`, `StockBracket`, `DemandBracket`, `Stock`, `Demand`, `Consumer`, `Producer`, `Rare` | those, the two `_Localised` keys, and no other key allowed | those and **`IllegalElsewhere`** (1.5) |

All VERIFIED. What the sources say the fields mean: `IllegalGoods`, that the goods are illegal at this station; `StolenGoods`, that they were stolen; `BlackMarket`, that the sale was made in a black market; `AvgPricePaid`, the average price paid. **No source says what `MeanPrice`, the two brackets, `Producer`, `Consumer` or `Rare` mean**, beyond the types. VERIFIED.

### 1.3 How stolen goods were sold in 4.5.0.0

- **The 4 sales of stolen goods were made at an ordinary commodity market**, with `StolenGoods` true and no `BlackMarket` key. The station's government symbol is `$government_Anarchy;`, displayed as "Criminal", in a system of medium criminal security. That station lists the service `UnderworldContact` and no `blackmarket`. VERIFIED.
- **The one sale with `BlackMarket` true** has `IllegalGoods` true and no `StolenGoods`. VERIFIED.
- The manual's example of `MarketSell` pairs stolen goods with `BlackMarket` true. The 4.5.0.0 lines here do not. So a tool that keys on `BlackMarket` true misses how stolen goods were sold in this build. VERIFIED for the lines, INFERRED for the rule.

### 1.4 A trade's station and system

- **Every trade line's `MarketID` is that of the last `Docked` line before it**, 14 of 14, in the same file, with no `Undocked` between. The system of that `Docked` is the system of the last place line, 14 of 14. No `Location` with `Docked` true came between. VERIFIED.
- **`Docked` gives**, on every line: `StationGovernment` and its `_Localised` text, `StationEconomy` and `StationEconomies`, `StationType`, `StarSystem`, `SystemAddress`, `MarketID`, `StationServices` and `StationFaction`, an object `{Name, FactionState}` or `{Name}`. `StationAllegiance` is on 24 of 115 lines and is never Independent, so it is probably left out for an independent station. **`Docked` has no security key**: the system's security is on the place lines. VERIFIED, and INFERRED for the allegiance.
- **The government in 4.5.0.0** keeps the symbol `$government_Anarchy;`, and its `_Localised` text reads "Criminal" on 7 of 7 lines, where 4.4.2.1 wrote "Anarchy". The system government on the place lines does the same. VERIFIED.
- **`SystemSecurity` on `Location` and `FSDJump`:**

| Symbol | `_Localised` | 4.4.2.1 | 4.5.0.0 |
|---|---|---:|---:|
| `$SYSTEM_SECURITY_high;` | High Security | 57 | 6 |
| `$SYSTEM_SECURITY_medium;` | Medium Security | 90 | 5 |
| `$SYSTEM_SECURITY_low;` | Low Security | 134 | 24 |
| `$GAlAXY_MAP_INFO_state_anarchy;` (a lowercase `l`) | Anarchy; **Un-policed** in 4.5.0.0 | 32 | 7 |
| `$GALAXY_MAP_SECURITY_medium_criminal;` | Medium Criminal | 0 | 8 |

  VERIFIED. In 4.5.0.0 every un-policed line has the system government `$government_None;`, and every medium criminal line `$government_Anarchy;`. Low and high criminal were not seen; they are probably `$GALAXY_MAP_SECURITY_low_criminal;` and `..._high_criminal;`, the raw values Spansh lists (INFERRED).
- **Services:** `UnderworldContact` is only in 4.5.0.0 lines; `facilitator`, Interstellar Factors, only in older ones. `blackmarket` is on 20 of 93 older `Docked` lines and 8 of 22 of 4.5.0.0. VERIFIED.

### 1.5 `Market.json` and the `Market` line

- **The file** has `timestamp`, `event`, `MarketID`, `StationName`, `StationType`, `StarSystem` and `Items`. VERIFIED.
- **Its 388 items each have 16 keys:** `id`, `BuyPrice`, `SellPrice`, `MeanPrice`, `Stock`, `Demand`, `StockBracket` and `DemandBracket` (integers); `Name`, `Name_Localised`, `Category` and `Category_Localised` (strings); and `Consumer`, `Producer`, `Rare` and `IllegalElsewhere` (booleans). `Name` is a lowercase `$..._name;` symbol, and `Category` a `$MARKET_category_...;` symbol, 15 of them. Both brackets run from 0 to 3. VERIFIED.
- **`IllegalElsewhere` is documented nowhere.** It is not in manual v38 and not in the schemas at `128c100`, whose item schema allows no other key, so every item of the real file fails it. It was on all 388 items and true on 59. The reading of 2026-12-02, of a 4.4.2.1 file, listed no such key (`journal-files.md`), so it is probably new in 4.5.0.0. What it means is not known: by its name, that the good is illegal somewhere else than at this station. VERIFIED for the key, INFERRED for its age and meaning.
- **How the item figures relate:** `Producer` true exactly when `Stock` is above 0 (68 of 68); `Consumer` true exactly when `Demand` and `DemandBracket` are above 0 and `BuyPrice` is 0 (98 of 98). **222 items have `Stock` 0 and `Demand` 0 with both prices above 0**, all 141 rare goods among them. So a price above 0 does not mean the station trades the good. `MeanPrice` is 0 on 3 items. VERIFIED.
- **The `Market` line** never holds items. A `Market` line of the same market came after the dock and before 13 of 13 trades that were not at a black market, within the 60 seconds before on 7 of them and within five minutes on the rest. **There was none before the one black market sale**, of any market. So opening the commodity market writes the line and the file, and opening the black market probably writes neither. VERIFIED for the counts, INFERRED for the rule (one case).
- **The file is the last market opened, not the station the player is at.** At the time of the check its `MarketID` was that of the last `Market` line and not that of the last `Docked`. VERIFIED.
- **The side files** are the same nine as on 2026-12-02. No file is new in 4.5.0.0. VERIFIED.

### 1.6 Whether legality is written anywhere

Every key whose name holds `Illegal`, `Legal`, `Prohibit`, `Smuggl`, `BlackMarket` or `Criminal`:

| Where | Key | Lines |
|---|---|---:|
| `MarketSell` | `BlackMarket`, `IllegalGoods` | 1 each |
| `ShipTargeted` | `LegalStatus`, a target's | 541 |
| `Statistics` | `Smuggling` and keys under it: lifetime totals, renamed in 4.5.0.0 | 49 |
| `Statistics` | four `Search_And_Rescue` keys for legal and illegal salvage | 49 each |
| `Market.json` | `Items[].IllegalElsewhere` | 388 items |

VERIFIED. **No line or file says which commodities are illegal at a station.** The nearest are the flag on a sale and `IllegalElsewhere`.

## 2. Spansh

### 2.1 The calls

51 read-only calls between 04:35 and 04:43 UTC on 2026-12-13: 12 GETs (value lists, field lists, `/api/station`, `/api/dump`) and 39 searches in the server's own request shapes. Every call answered HTTP 200, in 0.7 to 2.4 seconds. **A search's `count` stops at 10,000**, so a filter is judged by its rows or by a count below that. VERIFIED.

### 2.2 The body a station is on

- **A planetary station's row names its body:** `body_name`, `body_id64`, `body_type`, `body_subtype`, `body_gravity`, `body_has_atmosphere` and `body_has_rings`, on 39 of 39 planetary rows, with `latitude` and `longitude` on 36. Ehrlich City in Sol has `body_name` `Mercury`. VERIFIED.
- **An orbital station's row names no body**, 0 of 43, nor does `GET /api/station/<market_id>`, nor the system dump, where an orbital station sits at system level and a planetary one under its body. **No source names the body an orbital station orbits.** VERIFIED for these samples.
- **The body is a searchable field** (`GET /api/stations/searchable_fields` lists `body_name`, `body_id64` and the other five). **The shape matters:** `"body_name": {"value": "Mercury"}`, a plain string, finds the 3 stations on Mercury; `"body_name": {"value": ["Mercury"]}`, a list, finds 0 with no error; `"body_id64": {"value": [<id>]}` finds the same 3. Whether the string form is an exact match everywhere is not settled; `body_id64` is. VERIFIED.
- The system dump costs 247 KB for Ross 128 and 402 KB for Lave, nearly all of it markets, outfitting and shipyards. No smaller form was found. VERIFIED.

### 2.3 Government, allegiance and security

- **A station row's `government` is its controlling faction's**: 32 of 32 rows of Sol, Alioth, Lave and Diaguandri agree with that faction's entry in the system's list. Four more stations are controlled by something outside the system's list: two engineers' bases (`Engineer`), a Power's carrier, and a rescue ship. VERIFIED.
- **`allegiance` is left out when the faction is Independent** (6 rows), and the value list holds Independent on 2 stations in the whole galaxy, so a filter for Independent finds 2. Empire, Federation and Alliance filter correctly. VERIFIED.
- **The stations `government` list** has 16 values: Anarchy, Communism, Confederacy, Cooperative, Corporate, Democracy, Dictatorship, Engineer, Feudal, Megaconstruction, None, Patronage, Prison, Prison Colony, Private Ownership and Theocracy. **There is no `Criminal`.** The systems list is unchanged, with Anarchy and no Criminal. VERIFIED.
- **The systems `security` list now has `High Criminal` (123 systems), `Medium Criminal` (207) and `Low Criminal` (988)**, beside the raw values `$GALAXY_MAP_SECURITY_..._criminal;` (31, 52 and 322) and the four old names. A filter on the three names works. **A station row has no system security**, and it is not a station field. VERIFIED.
- The `services` and `type` lists are unchanged since 2026-12-09: 43 and 15 names, `UnderworldContact` among the services. VERIFIED.

### 2.4 Filters that work

Each row returned was checked.

| Filter on the stations search | Result |
|---|---|
| `"updated_at": {"comparison": "<=>", "value": [<from>, <to>]}` | every row inside the window |
| `"type": {"value": ["Planetary Port"]}` | every row of that type |
| `"government": {"value": ["Anarchy"]}` | every row Anarchy |
| `"allegiance": {"value": ["Empire"]}` | every row Empire (Independent fails, 2.3) |
| `"prohibited_commodities": [{"name": {"value": ["Narcotics"]}}]` | every row lists it |
| `body_name` as a string, `body_id64` as a list | 2.2 |

VERIFIED. **One station has a time in the future:** a station in Sol was "updated" in 2198. A window that ends now leaves it out; one with a far bound lets it in. VERIFIED.

### 2.5 The whole market of one station

- **A stations search row always carries the station's whole `market` list**, with or without a market filter, and a search by exact station name returns it. No way was found to ask for part of a row. VERIFIED.
- **Sizes:** Abraham Lincoln's row is 88 KB, of which its market of 355 entries is 46 KB; Jameson Memorial's is 184 KB, nearly all of it 1,044 modules, with a market of 129 entries. Over 36 rows a row was 13 to 199 KB. `GET /api/station/<market_id>` gives the same record, 56 to 170 KB for the four stations asked. VERIFIED.
- **A market entry** has `commodity`, `category`, `buy_price`, `sell_price`, `supply` and `demand`, and `is_rare` and `is_home_station` when true (13,866 entries of 73 stations). **There is no mean price, no bracket and no mark of a prohibited good.** The row has `market_updated_at`. VERIFIED.
- **Padding:** Abraham Lincoln, under repair, lists 355 commodities, of which 320 have supply 0 and demand 0 with prices above 0. A market answer has to read supply 0 with demand 0 as not traded, as `Market.json` needs (1.5). VERIFIED for the counts.

### 2.6 Black markets

- **Stations listing the `Black Market` service** (the 13 types the server searches): 4,391 updated since 2026-12-09T07:00:00Z, and more than 40,000 before (every window hit the cap; the week before the update alone held 8,185). VERIFIED.
- **Within 100 ly of Sol**, 489 of the 4,696 stations updated since the update list a black market (10.4%), against 2,969 of the 8,568 updated in the 30 days before it (34.7%). Whether those 489 still have one is not known, since a station's update time can move with a report that carries no services. VERIFIED for the counts.
- **Nothing in Spansh holds a black market price**, in a row, a record, a dump or a field list. VERIFIED.
- **What a station prohibits is held:** `prohibited_commodities`, a list of `{"name"}`, on 26 of 73 rows with a market, searchable, with 19 names in its value list: Slaves, Narcotics, Imperial Slaves, Combat Stabilisers, Battle Weapons, Tobacco, Landmines, Personal Weapons, Bootleg Liquor, Onionhead Gamma Strain, Nerve Agents, Liquor, Beer, Wine, Apa Vietii, Consumer Technology, Performance Enhancers, Progenitor Cells and Nanomedicines. **A prohibited good never appears in the same station's market list** (0 of 26). VERIFIED.
- **Nothing marks a criminal market:** no service and no station field. What marks a criminal place is the system's security (2.3) and the government Anarchy. VERIFIED.

### 2.7 Illegal goods in market lists

| Station | Narcotics, Slaves, Battle Weapons | Other illegal goods listed | Prohibited list |
|---|---|---|---|
| Three stations of Anarchy factions near Sol, two in low criminal systems | Narcotics at all three, with supply; Slaves at all three, with supply at two and demand at one; Battle Weapons at two, with supply | 5 to 8 more of the 11 checked | none |
| Abraham Lincoln (Sol, high security) | none | none | no key |
| Daedalus (Sol, high security) | none | none | 11 goods, those three among them |
| Lave Station (Lave, high security, Corporate) | none | Personal Weapons and Onionhead Gamma Strain, with demand | none |

VERIFIED. **Anarchy stations trade illegal goods in their ordinary market list, with prices and stock.** High-security stations leave them out and, where the data has it, list them as prohibited.

## 3. The game's rules

**Labels in this section:** **FRONTIER** (Frontier's update notes, dev logs, Galnet or Steam announcements), **COMMUNITY** (named, with its date; a community figure is never a rule), **NOTHING FOUND**. Read on 2026-12-12. Frontier's list of update notes still ended at 4.5.0.0: no hotfix. The Frontier forums, the Fandom wiki and Reddit could not be read whole, so what is said of them comes from search snippets; the Fandom pages "Illegal Goods", which has a table of legality by government, and "Black Market" were not read. Earlier findings are in `law-and-disorder-announced.md` and `law-and-disorder-impact.md`; this section adds to them.

### 3.1 Criminal markets

- **FRONTIER, 4.5.0.0 notes (2026-12-09):** illegal commodities can now be bought through criminal markets and sold at black markets in lawful space. Buying from a market a criminal faction controls and selling at a lawful faction's black market benefits the criminal faction that supplied the goods. Criminal factions now take stolen goods on their open commodity market. The galaxy map gains filters for Criminal Systems, Criminal Commodities Market and Record Cleaner locations.
- **Not a screen of its own, as far as anything says.** Frontier's words, "their open commodity market" and the filter's name, point to the ordinary commodity market of a port a criminal faction owns. That is a reading of the notes, not Frontier's statement. EDDI's station services hold no such service, and Spansh none (2.6).
- **Where:** the notes tie it to who owns the market, not to the system's security, and they speak of criminal factions owning ports in lawful systems of low, medium and high security (3.2). So a criminal market can be in a lawful system. INFERRED from the notes.
- **What it sells: NOTHING FOUND.** No list of goods, and no new commodity named. FRONTIER, Update 10 (2022-01-25): Odyssey settlements of criminal factions prefer to export goods that are illegal elsewhere. Spansh's data shows stations of Anarchy factions listing illegal goods with stock (2.7).
- **COMMUNITY, Steam discussions of 9 to 11 December 2026:** at criminal stations stolen goods are sold on the ordinary market, with no black market needed; such a market buys only what it has demand for; the map's filter shows what the player saw at their last visit.

### 3.2 Where a black market is after 4.5.0.0

**FRONTIER, 4.5.0.0 notes.** A black market is at markets not owned by a criminal faction, by the system's security and the criminal factions in it:

| Security | Condition | Black market |
|---|---|---|
| Low | any criminal faction in the system | at every market not of a criminal faction |
| Medium | a criminal faction owns a dockable port eligible for a black market in the system | at every market not of a criminal faction |
| High | the same as medium | at planetary ports only |
| Un-policed | not covered (uninhabited systems) | not covered |
| Low criminal | none | no black markets |
| Medium criminal | a faction that is not criminal owns a market | at the planetary port |
| High criminal | a faction that is not criminal owns a market | present, at any kind of port |

The notes add that some ports of criminal factions in low-security systems have a black market as a contact, and so do "player-controlled megaships", which they do not explain. They never say what makes a port eligible. **Two older rules are not mentioned, and whether they still hold is NOTHING FOUND:** a controlling faction in Civil Unrest opens a black market (FRONTIER, Updates 10 and 11, 2022), and Archon Delaine's systems open black markets while Pranav Antal's Fortified and Stronghold systems close them (FRONTIER, Ascendancy Update 1, 2024-11-20). COMMUNITY (Steam, 9 to 11 December 2026): many black markets found closed after the update, open ones at planetary ports, which fits the table.

### 3.3 What a black market pays

- **FRONTIER, 4.5.0.0:** nothing on what a black market pays. Stolen goods can be sold at black markets "like illegal goods", and sales move the market owner's security and influence.
- **"A bigger payday" at higher security is the November dev log's, before release.** The shipped notes keep only the risk: higher-security systems are a greater threat to smugglers. Neither ties a price to security. Under the table above, high-security systems have black markets at planetary ports only.
- **FRONTIER, earlier:** black markets pay full market value for illegal goods (Update 9, 2021-12-09); Anarchy factions pay full market value for stolen goods (Update 12, 2022-06-07). Frontier never says whose market value.
- **COMMUNITY, all before 4.5.0.0:** after Update 9, stolen goods sell at 75% and illegal goods at 100% (Frontier forum thread, December 2021); a black market pays about 25% below normal prices, moved by system states as the open market is (forum, about 2024; Fandom).
- **A black market price as a share of the galactic average: NOTHING FOUND**, before or after the update. What there is ties it to the station's own market price, less a markdown for stolen goods.
- **FRONTIER, community goal of 10 December 2026:** a smuggling goal gives its goods a price multiplier of 8. That belongs to the goal, not to black markets.

### 3.4 Illegal goods

- **The jurisdiction decides, in layers that change:** the government (FRONTIER, 2014, as reported by GameWatcher; Galnet of 2026-12-10 names goods illegal under a theocratic faction's laws), Powerplay (FRONTIER, 2015: Powers make goods legal or illegal in their systems; 2024: one Power's systems flag Imperial Slaves and Narcotics) and temporary faction states (FRONTIER, 2021 and 2022: a state can make goods illegal for a while, or weapons legal). So it is not a fixed table. COMMUNITY (Fandom): allegiance matters too. Whether 4.5.0.0 changed any of it, or what is illegal in criminal space: NOTHING FOUND.
- **The game keeps a list of prohibited goods for each station:** COMMUNITY (Fandom): the system map shows it; TOOLS: EDDN's commodity schema carries a station's `prohibited` list, from Frontier's companion API, not from `Market.json`. Spansh's `prohibited_commodities` (2.6) is that list as players report it.
- **A good a station does not list is a weak hint of illegality.** Most markets trade few of the commodities (FRONTIER, 2014), so most absences come from the economy. COMMUNITY: a good can be sold only where it is not prohibited, and the map's market panel says when a commodity is illegal at a market.

### 3.5 Selling in criminal systems

FRONTIER, 4.5.0.0: the open-market sale in criminal systems is said of pirated, so stolen, cargo; criminal factions take stolen goods on their open market. That it holds for illegal goods in general is not stated. COMMUNITY (Fandom, before the update): an Anarchy government prohibited nothing. The price since the update: NOTHING FOUND. The four sales of 1.3 fit the rule: stolen goods, sold at the ordinary market of a criminal faction's station.

### 3.6 The galactic average

FRONTIER: the market's galactic average column shows a commodity's average price (Beyond recap, 2018-01-19), and "Galactic average prices were updated" in a patch (Fleet Carriers Update Patch 2, 2020-06-30). So Frontier sets the figure and changes it in patches; it is not a live average. That `MeanPrice` in `Market.json` is that figure is INFERRED from its name and the screen; no source says so. No change to it in 4.5.0.0 was found.

CHECKED IN THE GAME, 2026-12-13: the owner compared `current_market`'s `mean_price_cr` with the market screen's galactic average column at one station, on six commodities; all six were equal. That is one market on one day, not a source, and no documentation of `MeanPrice` was found since.

### 3.7 Outside the questions

FRONTIER, Galnet of 2026-12-09 (lore): the Pilots' Federation resets every commander's criminal history in every jurisdiction. The update notes do not say that the game reset anything. If it did, `fines_and_bounties` would still count the fines and bounties of lines written before the update, inside its look-back. Not checked.

### 3.8 The requests' beliefs against the sources

| Belief | Verdict | Strongest source |
|---|---|---|
| Criminal factions own criminal markets that sell illegal goods openly | **Supported**, with no list of goods; most likely the ordinary market of a criminal faction's port | FRONTIER, 4.5.0.0 notes |
| Lawful factions' black markets buy them | **Supported**; in medium and high criminal systems black markets are at the markets of factions that are not criminal | FRONTIER, 4.5.0.0 notes |
| Higher security pays more | **Not supported as a price rule**: the shipped notes speak of risk only | FRONTIER, November dev log against the 4.5.0.0 notes |
| Black market presence changed with 4.5.0.0 | **Supported**, with the rule of 3.2 | FRONTIER, 4.5.0.0 notes |
| A black market price is a multiple of the galactic average | **No support**: the sources tie it to the station's own price, and the galactic average is a figure Frontier sets | FRONTIER, Update 9 and 2020-06-30; COMMUNITY, 2021 to 2024 |
| A good a lawful station does not list is a hint that it is illegal there | **Weak**: most absences come from the economy, legality changes with states and Powers, and the game keeps a prohibited list for each station | FRONTIER, 2014; COMMUNITY, Fandom; EDDN's schema; Spansh (2.6) |
