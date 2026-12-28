# Acceptance questions

**Status:** drafted by Claude and approved by the owner as drafted, 2026-12-04. Changing a question means changing its scenario in `internal/scenarios`.

These are the questions the tools must answer: the searches, the minor factions of one system, the distance between two systems, a route between two systems, and the player's own state. Each one is used three ways:

- as a scripted scenario in its tool's tests: a search, a distance or a route against recorded data, or data made by hand where a recording would hold players' fleet carriers, and against the real Spansh, a question about the player's state against a hand-built journal folder and against the real journal folder;
- in the blind test of the tool descriptions after the run;
- by the owner in Claude Desktop, as the hands-on check.

System names are well-known public systems, used as examples, and the minor faction a question names, Mother Gaia, is one of the game's own story, which controls Sol; the other two that FR3 names are made up. Most search and distance questions name their systems, a search its reference system and a distance both of its ends, as RT1 names both ends of its route. A question that names none, such as S6 and D3, or only the end of a route, as RT2, starts from the system the player is in, read from the game's journal files; its scenario is asked against a hand-built journal folder whose player is in Sol. Y12 names neither its system nor its Power: it also searches by the Power the player is pledged to, read from the same files, and is asked against a hand-built journal folder whose player is in Sol and pledged to a Power that does not exist in the game. A question about a ship in storage, such as SL7 and EP4, names the ship by the id its hand-built journal folder gives it; asked of the real journal folder, it takes the id from what `stored_ships` answers first.

## `find_stations`

| Id | Question | What it exercises |
|---|---|---|
| S1 | Where is the nearest raw material trader to Sol with a large landing pad? | Material trader kind, pad size, sort by distance |
| S2 | Is there a Guardian technology broker within 100 ly of Shinrarta Dezhra that is not on a planet and is less than 2,000 ls from the star? | Technology broker kind, distance limit, planetary filter, arrival distance |
| S3 | Where is the nearest Record Cleaner to Deciat? I do not want a fleet carrier. | A named service, the Record Cleaner the game's update 4.5.0.0 added; fleet carriers left out by default |
| S4 | Which stations in Sol have a shipyard? | A search kept inside one system |
| S5 | What services does Jameson Memorial in Shinrarta Dezhra offer? | A station found by name |
| S6 | Where is the nearest raw material trader with a large landing pad? | No reference system: the search starts from the player's system |
| S7 | Which stations in Sol does the faction Mother Gaia control? | A named minor faction in control of a station; what controls each station |
| S8 | Which stations within 30 ly of Sol prohibit Narcotics? | A commodity a station prohibits, from Spansh's list of prohibited goods; each station's government and allegiance; no warning, since no covered list is used |
| S9 | Which surface outposts and ports within 60 ly of Sol have a criminal government and data reported since 9 December 2026, and on which body is each? | Station types, the government the game calls Criminal and Spansh Anarchy, the time of a station's record; the body a surface station is on |
| S10 | Which stations within 20 ly of Colonia can repair my ship? Count a fleet carrier only if anyone may dock at it. | Fleet carriers narrowed by who may dock, every other station kept; the carriers left out, one of unknown access among them, counted; a next page that follows the stations looked at |
| S11 | Which stations are on the surface of Mercury? | The body a station stands on, its name looked up and matched ignoring case; a surface station's body on its row |
| S12 | Which stations within 50 ly of Sol were visited most in the last six hours? | A sort by one of Spansh's visit figures, the highest first; what each row was sorted by |

## `find_commodity_markets`

| Id | Question | What it exercises |
|---|---|---|
| M1 | Where can I buy Tritium cheapest within 50 ly of Sol, with at least 1,000 in stock? | Buying, minimum supply, sort by price, fresh data only |
| M2 | Where is the best place to sell Platinum within 100 ly of Sol? I need a large pad and demand for at least 500. | Selling, minimum demand, pad size, sort by price |
| M3 | I need 200 Agronomic Treatment. Which is the nearest station to Lave that sells it, going by data no more than a day old? | Buying, sort by distance, a stricter freshness limit |
| M4 | Which rare goods can I buy within 30 ly of Lave, and at which stations? | The stations rare goods come from, as Spansh marks them; the default age of 30 days. An empty answer is right on a day no home station's market lists its rare good |
| M5 | Where can I buy Lavian Brandy within 30 ly of Lave, and is that the station it comes from? | A named rare good; its rare and home-station marks |
| M6 | Where within 60 ly of Sol can I sell Gold at a station that also has Universal Cartographics and a raw material trader? | Station filters joined with a commodity in one search; selling, sort by price |
| M7 | Where within 100 ly of Colonia can I buy at least 1,000 Tritium cheapest, going by data up to 30 days old? Show up to 25, and count a fleet carrier if anyone may dock at it or if it is not known who may. | A commodity search that keeps the carriers of unknown access because the call names them, each shown as unknown; the date of a carrier's record beside the age of its market |
| M8 | Where is the nearest station to Sol that sells at least 10,000 tons of Tritium for at most 51,000 credits a ton? | The most to pay, with the least supply, in one offer; sort by distance |
| M9 | Which station does Lavian Brandy come from? | A rare good named in a rare goods search: its one home station, in stock or not, with that good alone. An empty answer is right on a day the home station's market does not list the good |

## `station_market`

| Id | Question | What it exercises |
|---|---|---|
| MK1 | What does Daedalus in Sol buy and sell? | One station's whole market, found by its name: what it sells and what it buys, ordered by category and then by name; what is neither, left out and counted |
| MK2 | Which goods are banned at Abraham Lincoln in Sol? | The goods Spansh lists the station as prohibiting, or the note that it lists none, which does not mean that the station prohibits nothing |

## `find_ships_and_modules`

| Id | Question | What it exercises |
|---|---|---|
| P1 | Which is the nearest station to Sol that sells a Python Mk II? | Ship search; a ship name that Spansh spells differently |
| P2 | Where is the nearest 5A frame shift drive to Deciat? | Module search by name, class and rating |
| P3 | Where near Sol can I buy a 6A fuel scoop and a 5D life support in one stop, with a large pad? | Two modules at one station; pad size |
| P4 | Which stations within 60 ly of Sol sell a 5A frame shift drive and have a human technology broker? | A station filter joined with a module in one search |
| P5 | Where within 50 ly of Sol can I buy a Python for less than 50 million credits? | The most to pay for a ship; a price on every row |

## `find_bodies`

| Id | Question | What it exercises |
|---|---|---|
| B1 | Which landable bodies within 50 ly of Sol have at least 1% Polonium? | Material share on landable bodies |
| B2 | Which bodies within 100 ly of Sol have three or more biological signals? | Signal kind and count |
| B3 | Where are the nearest Painite hotspots to Sol? | Ring hotspot search, sort by distance |
| B4 | Which landable bodies within 100 ly of Sol have water geysers and no atmosphere? | Volcanism, in its three strengths; atmosphere |
| B5 | Which bodies within 100 ly of Sol have an icy ring and lie in a system no Power controls? | A ring type with the system's Powerplay state |
| B6 | Which bodies within 20 ly of Sol have an icy ring and lie in a system Jerome Archer controls? | A ring type with the system's controlling Power |
| B7 | Which bodies within 50 ly of Sol have Bacterium or Fungoida? | Genera by the names exobiology_log gives, sent under Spansh's own names; two genera meaning either; each row's genera |
| B8 | What is known of the body Shinrarta Dezhra A 1? | One body by its full name, looked up and matched ignoring case |
| B9 | Which landable bodies within 50 ly of Sol have the highest share of Polonium? | A sort by the share of a named material, the highest first, with no filter on it; the share each row was sorted by |

## `find_systems`

| Id | Question | What it exercises |
|---|---|---|
| Y1 | Which systems within 30 ly of Sol have a faction in Boom? | Faction state |
| Y2 | Which high-security Empire systems are within 50 ly of Achenar? | Allegiance and security together |
| Y3 | Which systems within 40 ly of Sol does Jerome Archer control? | Powerplay: controlling Power |
| Y4 | What is the security level of Achenar, and which Power controls it? | One system's own row |
| Y5 | Which systems within 100 ly of Sol have a criminal security level? | The three criminal security levels the game's update 4.5.0.0 added |
| Y6 | Which systems is the faction Mother Gaia in, nearest to Sol first? | A named minor faction present; its entry in each row |
| Y7 | Which systems does the faction Mother Gaia control, nearest to Sol first? | A named minor faction in control; the faction marked as controlling |
| Y8 | Which systems within 15 ly of Sol is the faction Mother Gaia not in? | A named minor faction absent, left out by the server; the systems the page looked at and left out |
| Y9 | Which unoccupied systems within 50 ly of Sol list Jerome Archer among their Powers? | The filter on a system's list of Powers; every Power of a row; conflict progress |
| Y10 | Which systems within 15 ly of Sol could a pilot pledged to Jerome Archer undermine? | A role for a named Power |
| Y11 | Which systems within 50 ly of Sol can Jerome Archer acquire that have a station with a market? | Acquisition with a station's service |
| Y12 | Which systems within 40 ly does my Power control? | No system and no Power named: both read from the journal |
| Y13 | What role does Sol have for a pilot pledged to Jerome Archer? | One system's row marked with its role |
| Y14 | Which systems within 60 ly of Sol have a criminal government and an extraction or refinery economy? | Government and primary economy together; two economies meaning either; the government the game calls Criminal and Spansh Anarchy |
| Y15 | In which systems within 60 ly of Sol does one minor faction hold at least 70% of the influence? | The least influence of one faction; the faction that has it on each row |
| Y16 | Which systems within 50 ly of Sol have a shipyard with a large pad within 100 ls of the arrival star? | A service, a large pad and an arrival distance, all of one and the same station; the nearest such station on each row |
| Y17 | Which systems within 50 ly of Sol are being undermined the most? | A sort by a Powerplay control figure, the highest first; what each row was sorted by |

## `find_stars`

| Id | Question | What it exercises |
|---|---|---|
| T1 | Where is the nearest neutron star to Sol that is the main star of its system? | A kind; the main star only |
| T2 | Which white dwarfs are within 100 ly of Achenar? | A kind that is many subtypes; a distance limit |
| T3 | Which systems within 15 ly of Barnard's Star have a main star I can scoop fuel from? | The scoopable kinds; the main star only |
| T4 | Which are the most massive stars within 100 ly of Sol? | A sort by a figure no other property of a row shows, the highest first; what each row was sorted by |

## `system_factions`

| Id | Question | What it exercises |
|---|---|---|
| SF1 | Which minor factions are in Sol, and which of them controls it? | Every faction of one system, none left out; the one that controls it |

## `system_distance`

| Id | Question | What it exercises |
|---|---|---|
| D1 | How far is Colonia from Sol, and how many jumps is that at 60 ly a jump? | Distance and the least number of jumps |
| D2 | How far is Achenar from Sol? | Distance alone |
| D3 | How far is Colonia from where I am? | No first system: the distance is measured from the player's system |

## `plan_route`

| Id | Question | What it exercises |
|---|---|---|
| RT1 | Plot me a route from Sol to Maia with neutron star boosts, for a ship of 400 t with a 32 t tank, a 5A SCO drive of 1,821.25 t optimal mass, a size 5 Guardian booster and 64 t of cargo, refuelling at every star I can scoop from. | A real route for a ship given by its figures alone, each figure with where it came from; the jump ranges and the least number of jumps that follow from them. Against the real Spansh it starts a plot, so only two live tests ask it |
| RT2 | Plot a route to Maia with neutron star boosts for my ship, refuelling at every star I can scoop from. | The same route with its start, the ship's figures and its cargo read from the game's journal files, and nothing that names the ship sent; the warning of a ship with no fuel scoop |

## `commander_status`

| Id | Question | What it exercises |
|---|---|---|
| CS1 | Where am I right now, and am I docked? | Place, from journal events |
| CS2 | How many credits do I have? | Credits, and how fresh they are |
| CS3 | What ship am I flying? | The ship's identity, carried across an on-foot login |

## `ship_loadout`

| Id | Question | What it exercises |
|---|---|---|
| SL1 | What engineering does my frame shift drive have, and how far through its grade is it? | A module in full; a roll applied after the game's last loadout |
| SL2 | Which of my modules are not engineered yet? | The engineering filter |
| SL3 | How much power do my modules draw, against what my power plant gives? | Power draw and capacity |
| SL4 | What is my ship's jump range? | The game's own figure, and how old it is |
| SL5 | What would it cost to rebuy my ship? | The rebuy cost the game wrote with its last loadout, and how old it is |
| SL6 | How much ammunition do my weapons have? | The ammunition the game wrote with its last loadout, not the count now; a weapon with none |
| SL7 | What is fitted to my ship in storage, and how old is that? | A stored ship named by its id; a loadout only an older file holds, with a roll after it; no power draw |

## `plotted_route`

| Id | Question | What it exercises |
|---|---|---|
| PR1 | How many jumps are left on my plotted route, and which stars on it can I scoop fuel from? | Jumps left from the current system, which the answer names; star classes |

## `materials`

| Id | Question | What it exercises |
|---|---|---|
| MA1 | How much Arsenic do I have, and how much more can I hold? | A named material; count, cap and room |
| MA2 | Which of my materials are at their cap? | The clamp; the cap filter; a material whose cap is not known, left out and counted |
| MA3 | Which grade 5 encoded materials do I have? | Category and grade together |

## `ship_cargo`

| Id | Question | What it exercises |
|---|---|---|
| CG1 | What is in my cargo hold, and how much room is left? | The cargo file; capacity from the loadout; the ship whose hold it is, by type and id and never by its name |
| CG2 | Is any of my cargo stolen, and am I wanted? | Stolen goods; the legal state |
| CG3 | Am I carrying any Powerplay goods? | A row marked from the bundled Powerplay goods table; the units of such goods |

## `engineers`

| Id | Question | What it exercises |
|---|---|---|
| EN1 | Which engineers have I unlocked, and at what rank? | The login list; a single line merged into it |
| EN2 | How far am I from rank 5 with Felicity Farseer? | A named engineer in full; rank and the percentage toward the next |
| EN3 | Where is The Dweller, and how do I unlock them? | The engineers table; an engineer not yet unlocked |
| EN4 | What raises my rank with Felicity Farseer, and with Domino Green? | What raises a rank, the community's reading; an engineer on foot, for whom it is not known |
| EN5 | Which engineers can work on my generator, and to what grade? | A word read as one kind of module, Shield Generator, which the answer names; the highest grade each engineer offers on it |

## `engineering_plan`

| Id | Question | What it exercises |
|---|---|---|
| EP1 | What am I missing to take my frame shift drive to grade 5 Increased Range with Mass Manager? | One entry; a start from a half-finished grade; an effect; the shortfall; the ship flown, by type and id and not by its name |
| EP2 | I want grade 5 Dirty Drive Tuning with Drag Drives on my thrusters and grade 5 Overcharged on my power plant. What do I need in all, and how many rolls? | Two entries; totals over a plan; an engineer assumed for each |
| EP3 | What would it take to engineer a frame shift drive to grade 5 Increased Range with Felicity Farseer? | A kind of module; an engineer named; a rank that rises along the plan, by the third roll of the grade equal to it, and a total that is an estimate |
| EP4 | What would it take to get the frame shift drive of my ship in storage to grade 5 Increased Range? | A plan for a stored ship named by its id; a start from that ship's half-finished grade |
| EP5 | I want two frame shift drives at grade 5 Increased Range from Felicity Farseer. How many rolls will both take? | Two entries with one engineer, whose rolls count toward the rank together; a total that is an estimate |

## `material_trade`

| Id | Question | What it exercises |
|---|---|---|
| TR1 | I need 10 more Datamined Wake Exceptions. What is the cheapest trade from what I hold? | A grade up within a group; a source that cannot give the whole count; another category left out |
| TR2 | I need 3 more Rhenium. What can I trade for it and still have what my frame shift drive needs for grade 5 Increased Range with Mass Manager? | A trade beside a plan that keeps the one material that could pay: no option, and the count of what the plan alone rules out; the ship the plan is for, by type and id |

## `synthesis`

| Id | Question | What it exercises |
|---|---|---|
| SY1 | What can I synthesise right now, and how many times each? | `can_make_only`; each recipe counted alone, by its scarcest ingredient; a synthesis line applied to what is held; a recipe in doubt counted with its reason |
| SY2 | How many FSD injections can I make? | A kind by its own name; EDEngineer's effect of each grade; the one ingredient missing |
| SY3 | Can I synthesise ammunition for a Guardian gauss cannon? | A kind found by two words of its name; a recipe with no effect; the warning on a recipe in doubt |

## `missions`

| Id | Question | What it exercises |
|---|---|---|
| MI1 | Which missions do I have, where do they send me, and which expires first? | Details from an older file; a redirect; a mission with no details; expiry |

## `commander_ranks`

| Id | Question | What it exercises |
|---|---|---|
| RK1 | What are my ranks, and how far am I to the next combat rank? | The login's lists; a promotion since |
| RK2 | How do I stand with the Federation and the Empire? | The reputation with the four superpowers, each number with its word; a number on a threshold |

## `unclaimed_vouchers`

| Id | Question | What it exercises |
|---|---|---|
| UV1 | How much do I have in unclaimed bounties and combat bonds, and with which factions? | Awards by faction; a redemption for one faction |

## `stored_ships`

| Id | Question | What it exercises |
|---|---|---|
| SS1 | Where are my ships stored? | A list from an older file; a swap since; a remote ship |
| SS2 | What would it cost to rebuy each of my stored ships? | Each stored ship's rebuy cost from its last loadout line; a ship with none, said once |

## `stored_modules`

| Id | Question | What it exercises |
|---|---|---|
| SM1 | Do I have a 5A frame shift drive in storage, and where? | A list from an older file; the filters; a station the journal named and one it did not |
| SM2 | Which A-rated modules do I have in storage? | A filter by rating; a beam laser, whose rating the server does not know, left out and counted |

## `powerplay_status`

| Id | Question | What it exercises |
|---|---|---|
| PP1 | Which Power am I pledged to, what is my rank, and how many merits until the next? | A login with no Powerplay line: the rank found in an older file; the merits of the last merits line; the next rank by the rule; the weekly cycle |
| PP2 | Am I pledged to a Power? | No Powerplay line in any journal file: not pledged, and since when the journals were read |

## `current_system_politics`

| Id | Question | What it exercises |
|---|---|---|
| PO1 | Who controls this system, and is it my Power? | The Powerplay state and controlling Power against the pledge; the factions by influence; the controlling faction; a war |
| PO2 | Which Powers are trying to take this system? | A system no Power controls: its Powers and their conflict progress |
| PO3 | What are the politics here? | A place line that gives no politics: each part absent, and none said to be not known |

## `current_system_signals`

| Id | Question | What it exercises |
|---|---|---|
| SG1 | Which signals has the game listed in this system, and is there a Power conflict zone? | The list written before the jump's line, and written again: a row a type and name with the most lines of one second, never a sum; the Power conflict zone; the carriers counted by type with no name; the signal sources in the order they expire, an expired one marked; nothing of the systems before |
| SG2 | Are there unidentified signal sources here, and how long do they last? | A filter by type: the signal sources alone, with when each expires and what spawned it, a Power with the Power opposing it among them |
| SG3 | Has the game listed any signals where I am? | A system the game has written no signal of since the login: an empty list, known, and from when it counts |

## `fines_and_bounties`

| Id | Question | What it exercises |
|---|---|---|
| LS1 | What fines and bounties do I have on me, with which factions and in which systems? | Crime lines of the form of the builds before update 4.5.0.0, found only by the walk into an older file: a row by faction and system, the largest first; a payment by a faction's name that clears its rows and no other; a payment of fines that cleared no row, a record; the sums |
| LS2 | Do I have any fines or bounties on me? | Crime lines of the form the community's documentation of the journal gives for update 4.5.0.0: a record for each entry of each list, newest line first, with the figures the line wrote; no row and no sum, and not_known says why |

## `trade_log`

| Id | Question | What it exercises |
|---|---|---|
| TL1 | What have I bought and sold at markets, and what profit did I make on each commodity? | Purchases and sales in two files, the older found only by the walk, newest first: each with the station held when its market is the trade's, the government kept for that market then, and the system and security of the last place line; a station's government the game wrote as Anarchy before update 4.5.0.0 and as Criminal since; a login docked that gives the station; a sale at another market with its system and no station; a sale whose line named no commodity, shown by the name the code was given; a sale of goods not bought, counted apart and never as profit; the totals, the figures per commodity, and the latest smuggling price per commodity and station, a stolen sale with no black market mark among them |
| TL2 | Where have I sold smuggled goods, and what did each sale pay? | A filter by any of the three marks: the sales with a mark alone, no purchase, every figure of those alone |
| TL3 | What profit did I make on narcotics? | A filter by a commodity's name, which keeps a sale whose line named no commodity: its trades, its totals and its one smuggling price |

## `current_market`

| Id | Question | What it exercises |
|---|---|---|
| CM1 | What does the market here sell and buy, and at what prices? | The game's Market.json of the station the player is docked at, judged by its market id: the commodities the station trades, a stock or a demand above 0, in the file's order, with every figure and flag as the file wrote them, a 0 and a false among them; the commodities it does not trade left out and counted, a rare good and one marked illegal elsewhere among them |
| CM2 | Show me more of that market's commodities. | The second page of two rows: the rows in the file's order, the total on every page, and the next page |
| CM3 | What does the commodity market here trade? | A journal folder with no Market.json: the market not known, with how the game comes to write the file, and no row, total or station |

## `exobiology_log`

| Id | Question | What it exercises |
|---|---|---|
| EX1 | Which bodies have I sampled or mapped for exobiology, how far did I get with each species, and what have I sold? | Every body sampled, or mapped with genera, in two files, the older found only by the walk, newest first, each with its system, its genera and the genera no analysed species has; each species with its genus, its progress among the five words, its base value, a value in doubt marked and a made-up species with none, and whether it was sold; a death that clears an analysis not sold and keeps its body, with what the server took out for it counted and the death's time; one sale of two items, one matched to the older of two analyses of its species, the other to none; a species dropped by the Log of another; a body mapped with no genera left out; the unsold count and base value, with the values not known and in doubt counted |
| EX2 | What exobiology data have I not sold yet, and what is it worth? | A filter by what is not sold: the bodies that hold an analysed species not sold, those species alone, and the same figures |
| EX3 | What exobiology have I done in Alpha Centauri? | A filter by a system, matched ignoring case: its bodies and their figures, and the sale matched to no analysis, of the whole look-back |
| EX4 | Have I already analysed anything on Mars, Titan or Pluto? | A check of named bodies, matched ignoring case: the bodies found, newest first, with their figures, and the name of no record as typed |
| EX5 | Which of Mars, Ganymede and Callisto have I mapped, which genera are on them, and which genera have I not analysed yet? | A check of named bodies that gives a body mapped with no genera, no genus not analysed and no species, and an empty no_record when every name is found |

## `career_statistics`

| Id | Question | What it exercises |
|---|---|---|
| ST1 | How far from the start have I been? | One section, matched ignoring case: its figures as the game wrote them, a decimal among them, from the newest login's line, with that line's time |
| ST2 | What are my career statistics in the game? | Every section in order of name, under the game's own names, with every figure: a whole number of nine digits, a section of a made-up name, as an update could add, and a section with no number, whose values are counted; the count of values outside the sections |
| ST3 | What do my statistics say about my bank account and about piracy? | A section named with a space where the game has an underscore, the Merc Coin figure among its figures; a name the line has no section of, given back as typed, with the sections to choose from |

## `faction_reputation`

| Id | Question | What it exercises |
|---|---|---|
| FR1 | What is my reputation with Mother Gaia? | A faction of a system the player is not in, matched ignoring case: its last figure, found only by the walk into an older file, with the system and the time of the jump that gave it |
| FR2 | Which minor factions do I have a reputation with? | Every faction whose last figure is not 0, of two files, highest first: two equal figures in order of name, the newer of two figures of one faction, one below 0 last; the factions at 0 left out and counted |
| FR3 | How do I stand with Mother Gaia, Example Dock Workers and Example Nomads? | Three factions named: one at 0 given as any other, and one no line gives a figure for listed as not seen, with no figure of 0 |
| FR4 | Show me more of those factions. | The second page of two rows: the rows in the same order, the total and the count of those at 0 of every page, and the next page |
