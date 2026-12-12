# Game rules: what Frontier and the community say

**Date:** 2026-12-11. Status: **complete** for the six rules asked. Not spot-checked by a second reader.

**Read first, in the repository:** `docs/research/powerplay-and-reputation.md` and its verification; `docs/research/law-and-disorder-impact.md`, `law-and-disorder-announced.md` and their verification; `docs/feature-requests.md`, rows 8, P3, P4, P7 and P8. Nothing those settle is redone here.

**Rules of this file.** Every URL below was fetched on 2026-12-11 unless it is marked "search snippet" or "could not read". Inara was not read. Wording is paraphrased; a quoted sentence is quoted because its exact words are the evidence. Nothing here is from memory: where no source was found, the text says "no source found".

**Verdict words.** *Frontier-stated*: Frontier's own page, or Frontier's in-game text as a named page shows it. *Community-stated only*: players' guides, tools' code or forum posts, with no Frontier statement. *Not settled*: sources disagree, or none says.

## 0. Sources

### Frontier, read in full

Fetched with a plain `curl` and a generic User-Agent (HTTP 200; the fetch tool gets 403 from the same pages).

| Short name | URL | Date |
|---|---|---|
| Q&A | https://www.elitedangerous.com/en-US/news/powerplay-20-qa (same text: https://cms.zaonce.net/en-GB/node/5971) | 26 September 2024 |
| Ascendancy notes, 4.0.19.0 | https://www.elitedangerous.com/news/updates/4-0-19-0 | dated 22 October 2024 on the site's list; Steam's "Available Now" announcement is of 31 October 2024 |
| 19.01 | https://www.elitedangerous.com/news/updates/4-0-19-01 | 21 November 2024 |
| 4.1.2.0, Trailblazers Update 3 | https://www.elitedangerous.com/news/updates/4-1-2-0 | 29 April 2025 |
| 4.1.2.103, Trailblazers Update 3.4 | https://www.elitedangerous.com/news/updates/4-1-2-103 (same text: https://cms.zaonce.net/en-GB/node/6865) | 3 July 2025 |
| 4.2.1.0 | https://www.elitedangerous.com/news/updates/4-2-1-0 | 29 September 2025 |
| 4.2.2.0 | https://www.elitedangerous.com/news/updates/4-2-2-0 | 11 November 2025 |
| 4.3.0.0 | https://www.elitedangerous.com/news/updates/4-3-0-0 | 2 December 2025 |
| 4.3.1.0 | https://www.elitedangerous.com/news/updates/4-3-1-0 | 24 February 2026 |
| 4.4.0.0, Operations | https://www.elitedangerous.com/news/updates/4-4-0-0 | 30 June 2026 |
| 4.5.0.0, Law & Disorder | https://www.elitedangerous.com/news/updates/4-5-0-0 | 9 December 2026 |

All 35 update notes from 4.0.19.01 to 4.5.0.0 (`https://www.elitedangerous.com/news/updates/<version with dashes>`, listed at https://www.elitedangerous.com/news/updates?page=1 to 3) were fetched and searched for: Powerplay, merit, acquisition, undermining, reinforcement, Stronghold, Fortified, control score, conflict zone, control range, light years, rare goods, bounty, notoriety. Only the notes in the table say anything on the rules below. Steam's public news API for the game (600 items) was listed too; its Frontier announcements repeat the update notes and add nothing.

### Frontier's in-game text, as a community page shows it

- **FLC guide**, https://flcsheets.azurewebsites.net/Guide (footer "© 2024 - FLC", no author, no date). It says of its section on control levels that "The in-game manual describes these levels as follows", and gives the text. Its four activity lists are screenshots of the game's help screens: `/images/AcquisitionActivities1.png`, `/images/AcquisitionActivities2.png`, `/images/reinforcementActivities.png`, `/images/UnderminingActivites.png`, each read as an image. The screenshots are undated. They still list "Collect Escape Pods", which Frontier took out of the Powers' preferred activities on 29 April 2025 (4.1.2.0) and whose assignments it removed on 11 November 2025 (4.2.2.0), so they most likely show the game's text of launch, late 2024. They are not today's screens.

### Frontier staff post, read on a mirror

- https://devtrackers.gg/elite-dangerous/p/8b62bead-elite-dangerous-powerplay-2-0-merit-changes mirrors the staff post that opens forum thread 630583, "Powerplay 2.0 Merit Changes" (November 2024; the mirror shows no exact date, and a Steam thread of 20 to 21 November 2024 discusses it). The forum itself was not read.

### Community, read

| Short name | URL | Date | Kind |
|---|---|---|---|
| wiknow | https://wiknow.pages.dev/pp/acquisition.html, `/pp/reinforcement.html`, `/pp/undermining.html`, `/pcz-guide.html` ("Winters Frosty Wiki") | undated; cites the "April 2025 rebalance" and still gives +5% for undermining, so it predates 3 July 2025 | player guide; says its merit values are from the "FUC PowerPlay Activities document" and community testing, and that some are estimates |
| PPA | `Niceygy/PowerPlayAssistant`, commit `c604113` (2026-10-24), no licence: https://raw.githubusercontent.com/Niceygy/PowerPlayAssistant/main/src/database/systemDependencies.go and `src/utils/constants.go` | 2026-10-24 | a web tool's code |
| EDDI | https://raw.githubusercontent.com/EDCD/EDDI/de776580b53626443171ba830505ca3ffc5048b4/DataDefinitions/PowerplayState.cs and `Events/EventParsing.cs` | commit of 2026-12-09 | reader's code and comments |
| EMT | `Fumlop/EliteMeritTracker`, commit `b5632d0` (2026-11-05), GPL-3.0: https://raw.githubusercontent.com/Fumlop/EliteMeritTracker/main/emt_models/system.py | 2026-11-05 | tracker's code; read to check facts, never to copy |
| Just About guide | https://justabout.com/elite-dangerous/37813/an-elite-dangerous-powerplay-20-guide-and-review-created-by-veteran-players | 28 November 2024, updated 17 January 2025 | player guide, edited by the site's staff (not Frontier's) |
| Steam threads | `https://steamcommunity.com/app/359320/discussions/0/<id>`: 4638238612651008467 (Nov 2024), 592887778739554590 (Jan to Feb 2025), 595136433013925903 (26 Dec 2024), 6660355377992894038 (15 Nov 2024), 4638238788729001592 (Nov 2024), 4638239688793044836 (Nov 2024), 487876568235540120 (Dec 2015), 133256240743358036 (Feb 2017) | as given | player posts; none by staff |
| EDTools rares | https://edtools.cc/rares?a=about and https://edtools.cc/rares.json (footer "CMDR VicTic, v. 1.9 (2025-11-08)"; rows updated 2026-11-18 to 2026-12-11) | 2026-12-11 | community data from EDDN |
| Roguey | https://roguey.co.uk/elite-dangerous/help/res | footer 2024 | player guide |
| YesXorNo | https://yesxorno.substack.com/p/ed-bgs-and-pp2 | 29 January 2025 | player article; no figure in it |

### Could not read

- **forums.frontier.co.uk:** HTTP 403. Frontier's balance posts and the players' reference thread "Powerplay 2.0 Activities" (thread 629227) are there. Anything from the forum below is a **search snippet**, and says so.
- **elite-dangerous.fandom.com:** HTTP 402. The wiki was not read.
- **heatmap.sotl.org.uk** (a reference card a Steam post links): HTTP 500.
- **primagames.com / pcinvasion.com** and **gamestar.de** (press copies of the 1.02 change log of 2014): 403.
- **inara.cz:** not fetched, by the project's rule. Its guide (logbook 84502) is what several players cite for "20Ly or 30Ly".
- **Frontier's livestreams** (the forum thread "Powerplay 2.0 deep dive - Frontier Live 27th March", and the Frontier Unlocked of September 2024): no write-up found other than the Q&A above, which is of the September stream.

## 1. The reach of acquisition

**Frontier.**

- **Q&A, 26 September 2024**, on how far a Power's influence can spread: "As long as a system in populated by humanity and a Power can get a system with a control range that reaches it then a system can be influenced by Powerplay." A controlled system has a *control range*; Frontier gives no number.
- **The in-game manual, as the FLC guide gives it:** unoccupied systems can be acquired "providing they reside within the control range of one of your Power's Fortified or Stronghold systems." The same text says an Exploited system stays under control at the end of the cycle only if it is in range of a friendly Fortified or Stronghold system. So by Frontier's text, reach comes from Fortified and Stronghold systems, and an Exploited system needs reach, it does not give it.
- **The in-game help screens (FLC's screenshots, launch text):** several acquisition activities name "a Fortified or Stronghold system controlled by your Power that is in control range of the system".
- **No Frontier page read gives the range in light years,** and no update note from 4.0.19.01 to 4.5.0.0 mentions the control range or changes it. A forum search snippet has a player saying the same of the game: the help speaks of "in range" and never gives the range.

**Community: 20 ly from a Fortified system, 30 ly from a Stronghold.**

| Source | Date | What it says |
|---|---|---|
| Forum thread "Powerplay 2.0 : what we know from partners' streams" (**search snippet**), https://forums.frontier.co.uk/threads/powerplay-2-0-what-we-know-from-partners-streams.628705/ | date not seen; the thread is of the weeks around launch | a target must be close enough to one of the Power's Fortified or Stronghold systems, "(20LY for Fortified, 30LY for Stronghold.)" |
| Forum thread "Powerplay 2.0 Activities" (**search snippet**), https://forums.frontier.co.uk/threads/powerplay-2-0-activities.629227/ | from November 2024 | a supporting system is a Fortified or Stronghold system with the target inside its control range, 20 ly and 30 ly |
| Steam 592887778739554590 | 31 January 2025 | a player asks where "20Ly or 30Ly" comes from, since the in-game handbook does not say; the figure is traced to a player guide |
| wiknow, acquisition page | mid 2025 | "Within 20 ly of a Fortified system, or within 30 ly of a Stronghold" |
| PPA, `systemDependencies.go` lines 6 to 10 | 2026-10-24 | `fortified_range := 20`, `stronghold_range := 30`, used to join a Power's Fortified and Stronghold systems to the systems they support |
| EDDI, `PowerplayState.cs` comments | 2026-12-09 | Exploited: "The system has no expansion radius"; Fortified: a small one; Stronghold: a large one. No number. |
| Just About guide | January 2025 | gives one figure only, a "control bubble" of 20 ly around a Fortified or Stronghold system |

- **Where the number comes from.** One forum snippet has a player estimating about 30 ly by eye from the galaxy map. No source read says how 20 and 30 were measured. The game shows which systems are in reach without the number: in the Powerplay map mode, the Strategic View of a Fortified or Stronghold system draws a line to every system in its range (Steam 4638238612651008467, November 2024).
- **Disagreement.** Only the Just About guide differs, and by leaving the 30 out, not by another number. One Steam player (thread 4638238612651008467) failed to upload malware in a system 34 ly from a Stronghold and in one drawn as linked; the thread ends unresolved and blames bugs.
- **Changed since launch?** No sign of it: the same two figures are given from October 2024 to code of October 2026, and Frontier's notes are silent.
- **Not found:** whether the bound is inclusive; whether the distance is the straight line between the two systems (assumed everywhere, stated nowhere); whether a Power's headquarters counts as a Stronghold for reach.
- **For P7:** EDDI's comment on the journal's `Powers` key (`EventParsing.cs`, line 406) reads it as "a list of all powers within range to acquire this star system". That is EDDI's reading, not Frontier's.
- **Undermining and reach.** Frontier's help text for undermining names "systems controlled by Powers that you are not pledged to" with no range condition, while its acquisition text has one. The FLC guide says any hostile system but the capital can be undermined. The in-game manual (FLC) says a system is harder to undermine the more developed it is and the further behind its Power's front line it lies; wiknow gives four strengths (Standard, Moderate, High, Very High) with fewer merits each. No source read says a system must be in reach of one's own Power to be undermined. Two undermining activities need a Stronghold of one's own Power to fetch from, anywhere.

**Verdict.** That reach exists, comes only from Fortified and Stronghold systems, and that an Exploited system gives none: **Frontier-stated** (in-game manual as FLC gives it, and the Q&A). The figures 20 ly and 30 ly: **community-stated only**, consistently, by at least four sources that do not all copy one another (one of them code).

## 2. System states and their thresholds

**Frontier.**

- **The quantity** is the "control score" (4.1.2.103; "system control scores" in 4.2.2.0; "system scores" in the staff post of November 2024).
- **The in-game manual, as FLC gives it:**
  - Reinforcement moves a system from Exploited to Fortified to Stronghold. "There is a cap to how much a system can be reinforced in a single cycle", so one level per weekly cycle at most.
  - Undermining works against reinforcement and can take away at most one level per weekly cycle. The two cancel out: the side with more effort moves the level its way.
  - An Exploited system that is fully undermined becomes uncontrolled. Undermining a Fortified or Stronghold system can make the Exploited systems that only it supports collapse.
  - For an unoccupied system: "To take control a Power must react a control score threshold and be ahead in the control race at the end of the cycle. If no Power completes Acquisition in a cycle the race continues in the next cycle." Powers enter into conflict "if the Conflict Threashold is reached by at least two Powers" (both spelled so on the page).
- **When applied:** at the end of the weekly cycle (the manual's words above; a forum search snippet quotes the help as "at the end of the active weekly cycle"). The tick is on Thursdays (Ascendancy notes; `powerplay-and-reputation.md`, section 9).
- **Decay, 4.1.2.103 (3 July 2025):** control scores decay "on each weekly turn". Decay never takes a system below 25% of its current state's bar, so "Systems cannot change their state via decay alone". It is non-linear: more near the top of a state than near the 25% limit.
- **4.3.0.0 (2 December 2025):** speaks of "the threshold to drop a state (e.g. from Fortified to Exploited)", of a system "undermined to 10% beyond the threshold", and of one "undermined to unoccupied and then acquired within 1 cycle".
- **Merits against score, staff post of November 2024 (mirror):** merits were raised 6 times for exploration data and 4 times for every other source, and "The effect on system scores and therefore system conflict progression remains unchanged." So since then a merit is worth less score than before; Frontier gives no ratio.
- **Immune systems:** headquarters, at launch (Q&A); the starter systems (4.2.1.0).
- **No Frontier page read gives any threshold as a number.**

**Community.**

| Figure | Who | Notes |
|---|---|---|
| Acquisition takes 120,000 control points | wiknow; EDDI's scale for an unoccupied system (`EventParsing.cs`, line 454); forum snippet (thread 636958) | agreed |
| The conflict threshold: "~35,000 control points" | wiknow (acquisition and PCZ pages) | |
| The conflict threshold: 30% of the acquisition threshold, which is 36,000 of 120,000 | EDDI ("30+% progress"), EMT (`>= 30.00` is "Contested") | **differs from 35,000** |
| The span of each state's bar: Exploited 350,000, Fortified 650,000, Stronghold 1,000,000 | EDDI's scale (lines 457 to 465); EMT's `_DECAY_COEFFICIENTS` | `powerplay-and-reputation.md` already has these, as the readers' inference |
| "About 333,333 CP per level, with a 1M CP maximum"; 333,333 and 666,666 as thresholds | wiknow (reinforcement page); forum snippet (thread 636958) | **differs from 350,000 / 650,000**; another forum snippet says the requirement "is now 350 000 instead of 333 000", so the older figure may be a superseded one |
| Control points = merits ÷ 4, or ÷ 6 for exploration and exobiology | wiknow | fits Frontier's November 2024 post if a merit was one point before it; Frontier does not say so |
| The winner of an unoccupied system is the Power with the highest score at the end of the cycle, once one has reached the threshold; progress carries over | wiknow; Just About guide | agrees with the in-game manual |
| A system that passes to a Power with no Fortified or Stronghold in range may fall back to unoccupied at the next tick | Just About guide | agrees with the manual's rule for Exploited systems |
| Decay per week, as a fitted line by state | EMT, from forum data of "Cycle 36" | community estimate |

- **A side finding for `politicsProgressSentences`:** EMT subtracts the cycle's decay from the journal's `PowerplayStateUndermining` to get what it calls the real undermining (formula credited to "EDIntel"). By that reading the journal's undermining figure includes decay. Not Frontier's, and not checked.
- **Not found:** whether the multipliers of 2025 (section 3) change the score a merit gives, or only the merits; what the journal's conflict progress is a fraction of, from Frontier (the readers say the acquisition threshold); how a tie is decided.

**Verdict.** How a system moves (control score; reinforcement against undermining; one level a cycle; applied at the weekly tick; decay to no lower than 25% of the state; an Exploited system needs support; the acquisition race and the conflict threshold as ideas): **Frontier-stated**. Every number (120,000; 350,000 / 650,000 / 1,000,000; the conflict threshold; merits to points): **community-stated only**, and for two of them **not settled** (35,000 against 30%; 333,333 against 350,000).

## 3. Which activities earn merits where

**Frontier's own list is in the game**, as help screens (the players call it the Pilot's Handbook) and, per system, as a list of activities in the galaxy map's Powerplay panel (Steam 4638239688793044836). Frontier has published it on no web page read. The list below is FLC's screenshots of the help screens: Frontier's words, of launch (late 2024).

| Activity | Acquisition (a system the Power can acquire) | Reinforcement (a system the Power controls) | Undermining (a system another Power controls) | What it needs of the system, by the text |
|---|---|---|---|---|
| Bounty Hunting | yes | yes | **no** | wanted ships; vouchers need not be handed in |
| Power Kills | yes | yes | yes | ships or personnel of another Power |
| Commit Crimes | no | no | yes | |
| Holoscreen Hacking | yes | yes (resetting hacked ones) | yes | a port with holoscreens (stations and outposts, by the Ascendancy notes) |
| Scan Datalinks | yes | no | yes | a megaship |
| Scan Ships and Wakes | only in a conflict | yes | no | |
| Sell for Large Profits (40% or more) | yes | yes | no | a market |
| Sell Mined Resources (mined, not bought) | yes | yes | yes | a market |
| Sell Rare Goods (not from the same system) | yes | yes | no | a market |
| Flood Markets with Low Value Goods (under 500 credits) | only in a conflict | no | yes | a market |
| Hand in Cartography Data | no | yes | no | a port with Universal Cartographics |
| Hand in Biological Research Samples | no | yes | no | a Power contact |
| Hand in Salvage | no | yes | yes | salvage in the system; a Power contact |
| Collect Escape Pods | yes | yes | yes | **cut back by Frontier since:** no longer a preferred activity of any Power (4.1.2.0), and its assignments removed (4.2.2.0); whether collecting pods still gives merits is not said |
| Complete Aid and Humanitarian Missions | only in a conflict | yes | yes | |
| Reboot Mission Completion | yes | yes | no | (on foot, by wiknow) |
| Retrieve Specific Goods | yes | no | yes | a settlement with Power containers |
| Transfer Power Classified Data; Association and Political Data | yes | yes | yes | a settlement with data ports; a Power contact to return to |
| Transfer Power Research and Industrial Data | yes | no | yes | the same |
| Upload Powerplay-Specific Malware | yes | no | yes | a settlement with data ports; the malware comes from a Power contact in a Fortified or Stronghold system (acquisition) or a Stronghold (undermining) |
| Transport Powerplay Commodities | yes | yes | yes | a Power contact at a port; the goods come from a Fortified or Stronghold in control range (acquisition), or from a Stronghold that is not the target (reinforcement), or from a Stronghold (undermining) |

"Only in a conflict" is the screens' "Acquisition (Conflict)": a system the Power can acquire "where your Power is in conflict with at least one other Power". For acquisition, things taken out of the system (data, goods) go back to a Fortified or Stronghold system in control range of it.

**Frontier's changes since launch** (update notes, and one staff post):

| Date | Source | Change |
|---|---|---|
| 21 November 2024 | 19.01 | merits for destroying ship-launched fighters reduced |
| November 2024 | staff post (mirror) | merits ×6 for exploration data, ×4 for all other sources, ×20 for assignments; a reply in the thread: settlement data enabled again, rare goods and escape pods still disabled |
| 29 April 2025 | 4.1.2.0 | offensive actions +5% merits, reinforcing −35%; rare goods merits enabled again; escape pods replaced as the preferred activities of seven Powers; cartography and exobiology rates raised; "Powerplay system Local Ethos activities are now server driven, allowing for more dynamic changes" |
| 3 July 2025 | 4.1.2.103 | undermining +15% (from +5%); acquiring 0% (from +5%); reinforcing also on a sliding scale of −20% to +30% by the undermining of the past 24 hours |
| 11 November 2025 | 4.2.2.0 | on-foot transfer of power data gives score and merits again; no excess merits from selling one unit at a time or from low value commodities; escape pod assignments removed |
| 2 December 2025 | 4.3.0.0 | markers on the most undermined systems, with Power Conflict Zones, +25% for undermining and +35% for reinforcing in a marked system, and merit bonuses for undermining a system to unoccupied and acquiring it; at first only around HIP 87621; trade merits fixed |
| 24 February 2026 | 4.3.1.0 | fixes: reinforcement score for killing criminal commanders; PvP kills gave nothing |
| 30 June 2026 | 4.4.0.0 | Operations in "Powerplay Mode" undermine a chosen Power and give merits |

So Frontier changed the merit rules in at least eight updates in two years, twice by switching an activity off and on, and since April 2025 can change a Power's preferred activities from the server with no update at all.

**Community tables.** The players' reference list is the forum thread "Powerplay 2.0 Activities" (thread 629227; not read). wiknow gives merit values per activity, credited to the "FUC PowerPlay Activities document"; PPA has a short text for each activity.

**Where the community adds to, or differs from, the help screens:**

- **Mining.** wiknow: for acquisition, mine in a supporting Fortified or Stronghold system and sell in the target, and mining in the target itself does not count; for reinforcement, mine and sell in the same system. PPA: for undermining the goods must be mined in the system, for reinforcing it does not matter where. The help screens say only "mined and not purchased". **Not settled.**
- **Sell for Large Profits in acquisition.** wiknow and Steam 592887778739554590: the goods must be bought in a supporting system. The help screen does not say so.
- **Rare goods:** merits depend on the profit, best from about 200 ly away (wiknow, PPA).
- **Legality** (wiknow): data downloads, malware uploads and power kills in an acquisition system are crimes; holoscreen hacking carries a fine.
- **Once a cycle:** a megaship's datalink counts once per cycle per system (wiknow).
- **Stronghold carriers:** some undermining activities do not work in a Stronghold with a carrier (wiknow).

**Verdict.** The list of activities by role: **Frontier-stated, in the game only**; read here from a community page's undated screenshots, most likely of launch, so the list above is of late 2024 and one row is known to be cut back since. Merit values, and the conditions the screens do not give: **community-stated only**, and for mining **not settled**. There is no table from Frontier outside the game, and the game's own changes often.

## 4. Powerplay conflict zones and "legal combat"

**Frontier.**

- **Q&A (September 2024):** "there are Powerplay conflict zones and new USSs for Powerplay". Power security in a controlled system attacks a commander it finds is not aligned with it, and normal security does not.
- **4.1.2.103 (July 2025):** a new kind of community goal asks commanders "to destroy specific power-aligned ships within Power Conflict Zones"; a fix for such zones not starting.
- **4.3.0.0 (December 2025):** in a system marked for undermining, "Power Conflict Zones will generate, fully enabling combat as a viable means of undermining." Markers go to a Power's five most undermined systems (the note also says at most three markers per Power), update once a day, and were at first active only around HIP 87621. The zones are now listed across the whole system; before, only within 1,000 ls.
- **Help screens (launch):** Bounty Hunting is an activity in a system the Power can acquire and in a system it controls, and is not in the undermining list. Its text: collect bounty vouchers; "You do not need to hand in the vouchers." Power Kills is in all three lists.
- **4.5.0.0 (December 2026), which changes what is legal:**
  - Between two commanders pledged to different Powers, in a system either Power controls, nothing is a crime.
  - Criminal factions now issue fines and bounties as lawful factions do, and players can "support Criminal Factions with bounty hunting".
  - "All bounty vouchers are awarded on ship destruction whether the ship was scanned or not", and the Kill Warrant Scanner is gone.
  - A ship with an unconfirmed bounty may be attacked legally by others in the instance.
- **Not said by Frontier:** the conditions under which a Power Conflict Zone appears in an unoccupied system; whether a kill in one is ever a crime; the merits of a kill.

**Community.**

- **Where the zones appear:** in an unoccupied system where two or more Powers have passed the conflict threshold (wiknow's PCZ page; Steam 6660355377992894038, 15 November 2024: "They are usually in contested systems where two or more powers are over conflict threshold"). The galaxy map's Powerplay view has a Contested filter (wiknow). They are often missing or empty, a known fault (wiknow; Steam 595136433013925903). The zone is a signal source in supercruise, and the player picks the side of the pledged Power; a player must be pledged to a Power in the contest to earn merits (wiknow).
- **Merits in a zone:** on each kill, not when bonds are handed in (wiknow). Figures in posts range from 65 to 150 merits a kill (Steam 4638238788729001592, November 2024, before several rebalances).
- **Bounty hunting:** merits on the kill of a wanted ship, about 1 merit per 1,000 credits of bounty (Steam 595136433013925903, December 2024) or per 3,800 (wiknow, mid 2025). It counts in a system the Power controls or can acquire, and "No merits are earned at all" in a hostile system (the same Steam thread). PPA and a forum snippet: it does not work in anarchy systems, because nobody is wanted there. **That last point predates 4.5.0.0**, which gives criminal factions bounties; no source read says what holds now.
- **Where wanted ships are found:** resource extraction sites, which lie in the rings of a planet (Roguey), navigation beacons and signal sources (PPA's text). That is where the ships are, not a rule of Powerplay: no source read makes rings a condition of the merits.
- **Power kills** outside one's own space bring a bounty and lost standing with the local faction (Steam 595136433013925903; wiknow: illegal in an acquisition system). In a system of one's own Power they are not punished (Steam 6660355377992894038).

**Verdict.** That Power Conflict Zones exist, and that since December 2025 they generate in systems marked for undermining: **Frontier-stated**. That they appear in an unoccupied system once two Powers pass the conflict threshold: **community-stated only**. That bounty hunting counts for a pledged player in a system the Power controls or can acquire, with no need to hand the vouchers in: **Frontier-stated** (help screens of launch). That it earns nothing in another Power's system, the merit rate, and the anarchy exception: **community-stated only**; the anarchy exception is **not settled** since 4.5.0.0. Rings or an extraction site are no rule of the merits.

## 5. Crime after update 4.5.0.0

The earlier reports summarise the update notes. This section answers the six questions from the notes themselves (https://www.elitedangerous.com/news/updates/4-5-0-0, read whole), and adds what the earlier reports lack. Nothing here is from a journal.

**Who issues fines and bounties.**

- A crime is judged by two things: "the Faction it was committed against and the controlling Power of the system." "Fines and bounties are logged by the attacked Faction, Power and system it was committed in."
- Three kinds of issuer: a minor faction (criminal factions included, new), a Power, and, for a crime against another commander, the Pilots' Federation (a "PFB"). The cockpit shows a crime tier for each: "Your Crime Tier for Power/Pilots' Federation/Faction."
- A Pilots' Federation bounty is made at once, with no confirmation, except when the victim has crime reporting off, in an uninhabited system, or between commanders of different Powers in a system either Power controls.

**Commander or ship.**

- The crime is the commander's: an unconfirmed bounty is "attached to the commander as soon as it is committed", and "Confirmed crimes are assigned to a commander and notoriety is added to the ship."
- Notoriety is the ship's alone. "Hot modules do not exist"; ships and modules can be sold and transferred.

**Unconfirmed and confirmed.**

- A crime in a ship first gives an unconfirmed bounty. It is confirmed by an authority vessel's scan; at once for a crime against system security, inside a no-fire zone, or when the ship is destroyed or the commander dies; on foot by a reinforcement call or by Omnipol.
- It is cleared with no payment "by leaving the scene of the crime without being detected/scanned by the local authority."

**What clears a fine or a bounty.**

| Tier | How it is cleared |
|---|---|
| 1 (fines only) | paid on an authority's scan, through a comms option, or later at any Administrative Contact |
| 1 and 2 | paid at an Administrative Contact |
| 3 | the commander hands themselves in, to authority vessels or at an Administrative Contact, and goes to prison |
| 4 and 5 | paid at a Record Cleaner |
| a Pilots' Federation bounty | "on a Commander exiting jail or at an Record Cleaner contact from a high security criminal system" |

- The payer chooses between the local debt and all debt of the payable tier "across all jurisdiction". Paying a higher tier pays the lower ones too.
- **Being destroyed does not clear it for nothing.** "Commanders destroyed by system security or bounty hunters are sent to a prison ship and must pay for a ship rebuy as well as pay off their Crime Debt." Paid at a contact or to the authorities, a bounty costs its "unmodified bounty value"; "If they are killed they must pay off their full value." Surrendering saves the rebuy. There is no impound fee.
- **Time:** the notes name no expiry of a fine or a bounty. Before release Frontier said fines no longer turn into bounties with time (`law-and-disorder-announced.md`, from the October dev log).

**Where it can be paid, now that Interstellar Factors is gone.**

- "Interstellar Factors is now obsolete and removed."
- An Administrative Contact (or a Syndicate Administrator), in station and fleet carrier services.
- A Record Cleaner, which "only appears in systems with a security level of -2 or -3", that is medium or high criminal security, and only in some of them. The galaxy map has a filter for it.
- A prison ship, after surrender or destruction.
- Whether the issuing faction must be present at the contact where a tier 1 or 2 debt is paid: the notes do not say. (For handing in bounty vouchers they say any contact will do.) So the old rule of request 9, that the debt cannot be cleared where the issuing faction is present, has no source after the update.

**Notoriety.**

- It rises when a crime is confirmed: "The amount of Notoriety gained is directly proportional to the value of the bounty." More crimes in the same ship add to it. A ship involved in a Pilots' Federation bounty goes to the top level at once.
- It falls with play time **only** "when the relevant squadron perk is active" (the notes also call it the Crime Decay perk), or is removed for a fee at a Record Cleaner, the cost scaling with the notoriety.
- It makes scans by the authorities more likely. The HUD shows it. The notes' overview says it was reworked "Rather than forcing players to wait for penalties to expire."
- The notes give no scale and no rate.

**What "wanted" means where.** The notes' own examples:

- In any system controlled by a Power the commander committed a crime against, the Power considers them a criminal.
- In a system that holds a faction with a bounty on the commander, but is controlled by the Power the commander is pledged to, they are **not** considered a criminal; unless it is the system where the crime was committed, where the faction, and not the Power, does.
- In a system that holds the faction and is controlled by a Power "misaligned with the crime", only the faction considers them a criminal.
- In a system no Power controls, the faction that issued the bounty considers them a criminal.
- Bounty hunters act on the commander's criminal level whatever factions or Powers are present.
- The game shows it: a wanted-level view in the galaxy map, wanted information for ports and settlements in the system map, and the wanted level of the target system before a jump.
- Anonymous access is removed: a station identifies a commander and may refuse docking.

**The response by tier** (when scanned): tier 1, told to pay the fine and may do so at once; tier 2, must pay at once, and delaying or running adds a "fleeing authority" crime; tier 3, surrender and prison, or be attacked; tier 4, immediate combat; tier 5, combat and significant reinforcements.

**Community.** The update is two days old. A search found no guide written since release; the pages it returned describe the rules before it (notoriety decaying with time, Interstellar Factors) and are out of date.

**Not said by any source read:**

- the bounty value at which a tier begins;
- whether a fine or a bounty ever expires;
- what a death that is not by security or a bounty hunter does to the debt;
- whether selling the ship changes anything but the notoriety, which is the ship's;
- the scale of notoriety and the rate of the squadron perk;
- whether a "wanted" faction is so only in the systems it is present in, or only in those it controls. The examples say "containing", which is presence;
- anything about the journal (`docs/research/law-and-disorder-impact.md`).

**Verdict.** **Frontier-stated**, for everything above that the notes say. **Not settled** for the list of things they do not say.

## 6. Rare goods

**Frontier.**

- **The 1.02 change log (December 2014), search snippets only** (https://forums.frontier.co.uk/goto/post?id=1288947; the press copies gave 403): commanders "should now be eligible to only purchase rare goods up to their own personal allocation, instead of buying everybody else's ration as well." A snippet of press coverage adds a quote of the game's director then: rare goods are meant as low volume, high yield goods carried over a distance.
- **Help screens (launch of Powerplay 2.0):** rare goods sold for merits "cannot come from the same system they are being sold to." 4.1.2.0 (April 2025): rare goods merits enabled again.
- **No Frontier page read says what the allocation of a good is, or what decides it.**

**Community.**

- The allocation is per commander and per good, with a maximum that differs by good. Units already in the hold count against it; the stock grows back to the maximum over time and never beyond (Steam 487876568235540120, December 2015; a forum snippet gives a growth step every 10 minutes).
- It depends on the state of the system: "in boom" doubles it, by one player (Steam 133256240743358036, February 2017, who reports 15 against 10 for one good).
- **EDTools' file** lists 141 rare goods with an `alloc` and the port's states. Its about page says the data comes from EDDN and is updated daily; it does not say what `alloc` is, and a market message on EDDN carries the stock the reporting player saw. On 2026-12-11: `alloc` from 3 to 81, median 17; the 65 goods at a port with no state average 14.5, the 8 at a port in Boom alone 27.9, the 7 in Boom and Expansion 44.3. That fits "a state raises it" and proves no rule.
- The sale price rises with distance from the source, to a maximum at about 160 to 170 ly (EDTools) or 200 ly (wiknow, PPA; a search snippet of the wiki).

**Not found:** a Frontier statement of what decides the allocation; the base figure of any good from Frontier; whether rank or reputation matters; how fast it grows back.

**Verdict.** That each commander has a personal allocation of a rare good: **Frontier-stated**, in 2014, read only as a search snippet. What the limit of a good is and what decides it: **community-stated only** (a per-good figure, raised by the system's state), and in its detail **not settled**.

## Summary table

| Rule | Verdict | What a tool could give | What it must say it does not know |
|---|---|---|---|
| 1. Reach comes from Fortified and Stronghold systems; an Exploited system gives none | Frontier-stated (in-game manual as the FLC guide gives it; Q&A, 26 September 2024) | A Power can acquire an unoccupied system only inside the control range of one of its Fortified or Stronghold systems | Frontier gives no distance |
| 1. The distances: 20 ly from Fortified, 30 ly from Stronghold | Community-stated only (forum compilations of October and November 2024; wiknow; PPA's code of October 2026; no source gives another number) | "By the community's figures, 20 ly and 30 ly", as the server says of the rank rule | Whether the bound is inclusive; that it is a straight-line distance; whether Frontier has changed it (no note says so) |
| 1. Undermining needs no reach | Not settled (Frontier's help text gives no range condition; no source states one either way) | Nothing | Whether another Power's system can be undermined from anywhere |
| 2. How a controlled system moves: control score; reinforcement against undermining; at most one level a cycle; applied at the weekly tick; weekly decay, never below 25% of the state; an Exploited system needs a Fortified or Stronghold in range | Frontier-stated (in-game manual via FLC; 4.1.2.103; 4.3.0.0) | These rules, in words | The numbers |
| 2. Thresholds: 120,000 to acquire; bars of 350,000 (Exploited), 650,000 (Fortified), 1,000,000 (Stronghold) | Community-stated only (EDDI, EMT, wiknow); 333,333 per level is an older, competing figure | The journal's fractions as the game wrote them, as today; at most "by community tools' reading" for the spans | Frontier documents none of them; 350,000 against 333,333 is not settled |
| 2. Unoccupied systems: a Power must reach the threshold and be ahead at the end of the cycle, else the race goes on; a conflict starts when two Powers reach the conflict threshold | Frontier-stated as a rule (in-game manual via FLC); the conflict threshold's value is not settled (wiknow: about 35,000 points; EDDI and EMT: 30% of progress) | The rule in words; each Power's progress as the source gives it | The conflict threshold as a number; how a tie is decided |
| 3. Activities by role, with what each needs | Frontier-stated in the game only (help screens, read from FLC's screenshots of late 2024); merit values and extra conditions community-stated only; mining not settled | At most the launch list with its date, the row known to be cut back since, and that the galaxy map's panel shows a system's activities | That the list is current: Frontier changed the merit rules in at least eight updates in two years and can change a Power's preferred activities from the server |
| 4. Power Conflict Zones | Frontier-stated: they exist, and since 4.3.0.0 generate in systems marked for undermining. Community-stated only: they appear in an unoccupied system once two Powers pass the conflict threshold | That such zones exist and where players report them | When one appears; that one is there (no source the server reads lists them, and players report them missing) |
| 4. Merits by bounty hunting | Frontier-stated (help screens of launch): it counts in a system the Power controls or can acquire, vouchers need not be handed in. Community-stated only: nothing in another Power's system; the rate; not in anarchy systems (not settled since 4.5.0.0) | The role rule: reinforcement and acquisition systems, not undermining ones | The merit rate; what holds in criminal systems since 4.5.0.0; rings are where wanted ships gather, not a condition |
| 5. Crime since 4.5.0.0 | Frontier-stated (update notes of 9 December 2026) | Issuers (faction, Power, Pilots' Federation); the crime is the commander's and notoriety the ship's; where each tier is cleared; destruction by security or bounty hunters means prison and the full value; notoriety falls only under a squadron perk or at a Record Cleaner; the notes' examples of who considers the commander a criminal | Tier boundaries in credits; any expiry; other deaths; the scale of notoriety; whether the issuing faction's presence matters where a debt is paid; anything of the journal |
| 6. Rare goods allocation | A personal allocation exists: Frontier-stated (1.02, 2014, search snippet only). What decides it: community-stated only, detail not settled | That a commander can buy only a limited number of a rare good at a time, which differs by good | The figure for a good; what raises it (players say the system's state, such as Boom); how it grows back |
