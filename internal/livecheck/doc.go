// Package livecheck holds the checks that need the real journal folder of this
// PC or the network, each behind its test flag (`-journal`, `-network`) and
// skipped without it.
//
// Everything lives in its test files, as in archtest, and nothing imports it.
//
// # Running the journal checks, and what they print
//
// The journal checks read the real journal folder of this PC, read-only, and
// are skipped without their flag. They print counts, ids, durations and the
// names of checks and fields only; a symbol check may also print a game code
// its table lacks, a legal state word its list lacks, a signal type word its
// list lacks, or the symbol of a material the table holds whose display name
// in the journal differs from the table's name, never the display name; and
// the crime check may also print the name of a key of a crime or payment line
// that its list of keys lacks, never its value.
//
// Each exception is an owner decision recorded in docs/decisions.md (the first
// on 2026-12-05); a check prints no other name, line or value from a journal,
// in a log line or in a failure.
//
// The first reads the whole folder, asks the `Tracker`, checks the vessel and
// place rules against it, checks that every material, module, power plant,
// frame shift drive, Guardian FSD booster,
// star class, engineer, blueprint, experimental effect and pilot rank seen is
// in its table, that every display name the game gives a material of the table
// is the table's name, that the legal state of `Status.json` is on the list of
// the game's words, and that the type of every signal line is on the closed
// list of signal types, and logs, without asserting, the line `live symbols
// display_texts:`, which counts the display texts of a station's name, a
// listed mission's name, a stake and a modified value given as text that the
// raw lines hold and that the reader gave, checks every login's list of
// engineer progress against the progress the server held, checks every login's
// list of pilot ranks against the ranks the server held, checks every login's
// list of missions against the missions the server held, checks every list of
// stored ships against the ships the server held, and asks the power draw of
// two `Tracker`s, one after a deeper walk, and checks that they agree, that
// each draw used equals the module's engineered power draw and that no reading
// of the power file is whole and refused by the reader, and asks the stored
// modules and stored ships and checks that they equal what a full read of the
// look-back gives, checks every `Powerplay` line of a commander held as
// pledged against the Power the server held and that no rank it gives is above
// the rank the rule of merits gives, and counts the parts of the politics the
// reader gave and could not read on every place line against the raw place
// lines that hold the key of each part, reads the five side files,
// `Market.json` the fifth, and checks that none is whole and refused by the
// reader and none is still not ready
// after three readings, counts the rebuy costs and the ammunition the reader
// gave on every `Loadout` line against the raw `Loadout` lines that hold each
// key, and asks the loadout of every stored ship by its id and checks that it
// equals what a full read of the look-back gives, with the ship's rebuy cost,
// and that the ship flown asked by its id is what the question that names no
// ship gives, and counts the signal lines the reader gave, those with a name,
// those of a carrier and those with the time a signal source has left against
// the raw `FSSSignalDiscovered` lines, and checks that no carrier's name was
// read, and counts the crime and payment lines the reader gave, the lists of
// jurisdictions they give and the entries of those lists against the raw
// `CommitCrime`, `PayFines`, `PayBounties`, `CrimeConfirm`,
// `CrimeBountyPayoff` and `Surrender` lines and their `Jurisdictions` arrays,
// and reports, without asserting, what else it found, among them the keys of
// those lines that its list, the keys the community's journal schemas give
// them at commit `128c100`, lacks, and counts the purchases and sales the
// reader gave, their display names, their three marks given true and the
// sales of goods not bought, and the docking, login and carrier jump lines
// that give a station's government, against the raw `MarketBuy`,
// `MarketSell`, `Docked`, `Location` and `CarrierJump` lines that hold each,
// and reports, without asserting, how many of the trades a replay held had
// their station, and its government, known, and counts the scans, sales, sale
// items, mappings and genus entries the reader gave and the approaches that
// give a body id against the raw `ScanOrganic`, `SellOrganicData`,
// `SAASignalsFound` and `ApproachBody` lines that hold each, checks that no
// scan has a scan type the ledger does not know and that every sale item the
// reader gave was paid the species table's value, and reports, without
// asserting, what a replay's exobiology ledger made of them, and counts the
// sections and figures the reader gave of every `Statistics` line, and the
// values it counted and did not give, against the raw lines, and checks that
// each figure is the number the game wrote, and counts the factions with a
// figure of reputation on every place line, and those of the current
// commander's record, against a walk of the raw lines, and checks that the
// record agrees with the politics of the current system, and checks that the
// jump figures the server holds of a ship with an engineered drive give the
// game's own jump range, that each kind of stock drive gives one optimal mass,
// and that figures held as known are those of the ship's next `Loadout` line;
// the second runs the six replays: the materials replay, which checks
// every list of materials the game wrote against the counts the server held, a
// count above the one held after a Powerplay line of the commander being
// counted as an unlogged gain; the loadout replay, which checks every loadout
// the game wrote against the one the server held; the recipe replay, which
// checks that every engineering roll spent exactly what the tables' recipe
// says; the roll replay, which checks that every roll raised the module's
// progress by the step the roll rule gives, and that no rank with an engineer
// rose later than the rank rule says; the stored-module replay, which checks
// every list of stored modules the game wrote against the modules the server
// held; and the synthesis replay, which compares what every synthesis spent
// with the recipes of the synthesis table, counts each line as matched, not in
// the table, in doubt or differing, and fails only on a differing line, since
// the table is known to be incomplete; the loadout and stored-module replays
// set aside a module of a kind the game removed that a loadout or list of the
// removing build or a later one no longer has, and count it in `removed_kind`;
// the third is the privacy guard; the fourth asks the state tools of the built
// program, started with its default settings:
//
//	go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics|SideFiles|RebuyAndAmmunition|ShipLoadouts|Signals|Crimes|Trades|Exobiology|Statistics|FactionReputation|JumpFigures)$' -v -args -journal
//	go test ./internal/livecheck -run '^TestReplay(Recipes|Rolls|Materials|Loadout|StoredModules|Synthesis)$' -v -args -journal
//	go test ./internal/livecheck -run '^TestGuard$' -v -args -journal
//	go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp
//	go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe
//
// # Privacy and the growing folder
//
// The journals are private. No test prints the path of the real journal
// folder, which holds the Windows account name: a failure about the folder
// names its problem, never its path.
//
// The owner may be playing while a test runs, so the folder can grow under it.
// A test takes one reading of the folder and checks that reading against
// itself.
//
// # Reading the folder
//
// `TestLiveRead` reads the whole folder through `journal` and passes when no
// file is unreadable, no line is dropped, a `Login` is found and every file
// that holds a line has a header. `TestLiveTracker` asks a `Tracker` over the
// folder and passes when a commander, a place and a ship are known.
// `TestLiveVessels` and `TestLivePlace` are live comparisons, each a function
// over a journal folder: the vessel rule against every login block, and the
// system held at the end of a session against the next login's.
//
// # The symbol check
//
// `TestLiveSymbols` reads every line of the folder and passes when every
// material, module, power plant, star class, engineer, blueprint, experimental
// effect and pilot rank seen is in its table, in its `frame_shift_drives` and
// `guardian_fsd_boosters` lists, when every module fitted on a `Loadout` line
// that the module table says is a drive or a booster, engineered or not, is in
// the table of that name, the second passing with no booster fitted, in its
// `legal_states` list, when
// the word `Status.json` holds is in `commander.AllLegalStateWords`, and, in
// its `material_names` list, when every display name (`Name_Localised`) a full
// list of materials gives a material the table holds is the table's name,
// character for character, with nothing matched loosely, and, in its
// `signal_types` list, when the type of every signal line the reader decoded
// is in `commander.AllSignalTypes`, compared as written, case and all, passing
// with no signal line; it may print a game code its table lacks, a legal state
// word the list lacks, a signal type word the list lacks, as the game wrote
// it, or the symbol of a material whose display name differs, never the
// display name, and nothing else of the folder.
//
// It also logs one line, `live symbols display_texts:`, which it never
// asserts: for each of the four display texts the reader gives beside a plain
// value, the twins at their places in the raw lines that hold a text that is
// not empty or only spaces, counted with no decoder of `journal`, and the
// display texts in the events the reader gave, counts only.
//
// TestLiveSymbols checks that every material, module code, stock power plant,
// frame shift drive, Guardian FSD booster,
// star class, engineer id, blueprint, experimental effect and pilot rank the
// real journals write is in gamedata's table for it, that the legal state of
// Status.json is one of the words commander lists, and, in its list
// material_names, that every display name the game's full lists of materials
// give a material the table holds is the table's name for it, character for
// character, with no "s" dropped; it prints the symbol of a material whose
// name differs, never the display name; and, in its list signal_types, that
// the type of every signal line the reader decoded is on
// commander.AllSignalTypes, compared as written, case and all, printing a type
// the list lacks as the game wrote it, a word the game defines and no player
// types. Its check is a function over a journal folder, with a Logic test of
// its own.
//
// # The materials and loadout replays
//
// `TestReplayMaterials`, the materials replay, checks every list of materials
// the game wrote, material for material, against the counts the server held
// for that commander just before it, setting aside a commander's first list.
// The game writes no line for the materials of a Powerplay rank reward, so for
// a commander whose `commander.State` held a Powerplay line since the list
// before, read from the state just before the list, a count the list holds
// above the one held is an unlogged gain: it is counted, in the
// `unlogged_gain_lists=` and `unlogged_gains=` that end its count line, and
// the list still matches, by the owner's decision of 2026-12-06; a count below
// the one held, or a material held above zero that the list does not name,
// still fails, and no other replay allows anything of the kind.
//
// TestReplayMaterials is the materials replay: it replays every journal file
// through commander.State, one event at a time, and compares each full list of
// materials the game wrote, material for material, with the counts the State
// held for that commander just before it, setting aside each commander's first
// list.
//
// `TestReplayLoadout`, the loadout replay, checks every loadout the game wrote
// against the one the server held just before it, a modified value given as
// text by its plain text and no display text, and compares neither the rebuy
// cost nor the ammunition, which no line reports between two loadout lines.
//
// TestReplayLoadout is the loadout replay: it replays every journal file
// through commander.State, one event at a time, and compares each loadout line
// the game wrote with the loadout the State held for that ship just before it,
// slot by slot, leaving out only what the State holds as not known since a
// change, the cosmetic slots, and each ship's first line.
//
// Both it and the stored-module replay follow one rule for a kind of module
// the game removed, through one helper, `setAsideAsRemoved`: a module the
// server held that the game's list no longer names, or a slot the loadout held
// that fills with a module the game's loadout leaves empty, is set aside when
// its kind is one `gamedata.RemovedIn` names and the file that holds the list
// or the loadout has a known header whose version is at least that kind's
// update (`gamedata.VersionAtLeast`), since the game takes such a module
// without writing a line; it is counted in `removed_kind`, which ends each
// replay's first count line, and in no other figure. A held module of any
// other kind left without a pair, a removed kind's module that a list or
// loadout of an older build or of a file whose header is not known lacks, and
// a slot the game fills with another module still fail. `commander.State` is
// not changed for it.
//
// # The recipe, roll and synthesis replays
//
// `TestReplayRecipes`, the recipe replay, checks that every engineering roll
// spent exactly the table's recipe for its blueprint and grade, or for its
// effect, setting aside only a roll with no agreed recipe. `TestReplayRolls`,
// the roll replay, checks every roll of a blueprint through `commander.State`
// against the progress held before it plus `engineering.RollStep` at the rank
// held, within `engineering.ProgressTolerance`, setting aside only the four
// kinds of roll its plan names. It also checks the planner's rank rule, that
// roll `engineering.RankRiseRolls` of the grade equal to the player's rank
// with an engineer raises the rank by one, and logs what it found in the line
// `replay rank rises:`. `rises` counts every rank higher than the one held
// before, from a login's list or a line for one engineer, for each commander
// and engineer apart: `on_third` when as many such rolls as the rule asks came
// before it since the rank last changed, `sooner` when fewer did and `no_roll`
// when none did. `late` counts, once each, the ranks that had not risen after
// that many, seen at the next such roll or in the next login's list; a rise
// that follows is in `rises` and in none of the three. `rolls_at_base` and
// `elsewhere` add up to every roll of a blueprint, effects left out. Only a
// roll at the base, made while the player is in the system and at the base the
// engineers table gives for the roll's engineer, counts toward a rank. A roll
// elsewhere, one whose place or engineer is not known and one in a Legacy file
// among them, is set aside and never judged, since whether it raises a rank is
// not known. The test fails when `late` is above 0, and when `on_third` is 0,
// since the rule was then not tested; a rise that came sooner is no failure.
//
// TestReplayRolls is the roll replay: it replays every journal file through
// commander.State and checks that each roll of a blueprint raised the module's
// progress by engineering.RollStep for the rank the State held with the roll's
// engineer, within engineering.ProgressTolerance, setting aside only an effect
// roll, a roll on a full grade, on a slot whose engineering was not known, or
// with an engineer whose rank was not held. In the same reading of the folder
// it counts, in the line `replay rank rises:`, how many rolls of the grade
// equal to the rank, made at the engineer's own base, came before each rise of
// a rank, and fails on a rank that had not risen after
// engineering.RankRiseRolls of them, or when no rank rose on exactly that
// many. A roll made elsewhere is counted and set aside. The line holds counts
// only.
//
// `TestReplaySynthesis`, the synthesis replay, compares what every
// `commander.Synthesised` spent, by symbol in normal form with the counts of
// one symbol added up, with the recipes of `gamedata.AllSynthesisRecipes`,
// which holds no journal names, and counts each line in exactly one of four:
// `matched`, when the spend equals a recipe's ingredients, once however many
// recipes it equals; `not_in_table`, when no recipe has its materials
// together; `in_doubt`, when recipes have its materials in other counts and
// one of them is in doubt; and `differing`, when they do and none is. It fails
// when a line is `differing`, and for nothing else, since the table is known
// to be incomplete: a line the table lacks is counted, never a failure. It
// passes with no synthesis, and its line, `replay synthesis:`, holds counts
// only.
//
// # Engineers, ranks and storage
//
// `TestLiveEngineers`, the check of the merge rule of engineer progress,
// replays the folder through `commander.State` one event at a time and checks
// every login's engineer list against the progress the server held for that
// commander just before it: every rank held against the list's, and every
// engineer held in the list, setting aside a commander's first list; it
// reports, without asserting, how many lists agreed on every stage, since the
// game can send an invitation with no line. `TestLiveRanks`, the check of the
// rank rules, replays the folder through `commander.State` one event at a time
// and checks every login's list of pilot ranks against the ranks
// `commander.State.Ranks` held for that commander just before it, ladder for
// ladder, setting aside a commander's first list.
//
// `TestReplayStoredModules`, the stored-module replay, checks every list of
// stored modules the game wrote, as a whole, against the modules the server
// held for that commander just before it, judging transit at the time of the
// list and setting aside a commander's first list, the engineering of a module
// held as not known and the place of one in transit whose fetch was not held,
// and comparing no `Hot`; `TestLiveStoredShips` checks every list of stored
// ships the same way, ship id for ship id and place for place, setting aside
// only a commander's first list.
//
// # The power comparison
//
// `TestLivePower`, the power comparison, asks one `Tracker` for the loadout
// alone and a second for the unclaimed vouchers and then the loadout, over one
// reading of the folder (the same newest line, and the power file's own time
// unchanged around them, taken again at most three times), and checks that the
// two agree on the draw and on `draw_is_stale`, and that each draw used and
// not stale is within 0.005 MW of the module's engineered `PowerDraw`; whether
// or not a pair was judged, it fails when any reading it takes of the power
// file is `commander.SideUnusable`, or a view warns of one, and its line holds
// counts only, among them `another_ship`, `unusable` and `without_figure`, the
// modules the file lists with no figure.
//
// TestLivePower is the power comparison. It asks one Tracker over the folder
// for the loadout alone, and a second one for the unclaimed vouchers, which
// walks further back, and then for the loadout: the two views must agree on
// whether the draw is known, why not, and whether it is stale, since an answer
// does not depend on what was asked before; and where the draw is used and not
// stale, each module's figure from ModulesInfo.json must be within 0.005 MW of
// its engineered power draw. It judges only a pair of views of one reading:
// both read the same newest journal line, and the power file's own time, read
// before the first question and after the last, did not change. A pair that is
// not is taken again, at most three times; after that it passes, and its line
// says so.
//
// Its line, which starts "live power:", holds counts only, among them
// another_ship, 1 when the draw is left out because the journals show the file
// was written while the player's ship was another, unusable, and
// without_figure, the modules the file of the judged pair lists with no
// figure. Its judge is a pure function of the two views, which
// TestLivePowerLogic hands views built by hand. Its readers are made with the
// journal.Options it is given, a reader for each Tracker, and its Logic test
// passes Options whose Wait returns at once.
//
// # The side-file check
//
// `TestLiveSideFiles`, the side-file check, reads the five side files through
// `journal`, `Market.json` the fifth, and fails when one is `commander.SideUnusable`, or is still not
// ready on the last of at most three readings, an absent file passing; its
// line, `live side files:`, gives each file's state in the check's own four
// words, `absent`, `present`, `not_ready` and `unusable`, the market file's
// after `market=`, and the number of readings, and nothing of a file's
// content. `TestLivePower` and
// `TestLiveSideFiles` are given the `journal.Options` their readers are made
// with, and their `Logic` tests pass Options whose `Wait` returns at once.
//
// TestLiveSideFiles is the side-file check. It reads the five side files,
// Status.json, ModulesInfo.json, NavRoute.json, Cargo.json and Market.json,
// through journal, and fails when one is commander.SideUnusable: whole, and
// refused by the reader. A file that is not ready is read again, at most three
// readings of the five files in all, and fails the check when it is still not
// ready on the last; an absent file passes. Its line, which starts "live side
// files:", gives each file's state on the last reading in the check's own four
// words, absent, present, not_ready and unusable, in the order status=,
// modules_info=, nav_route=, cargo= and market=, and the number of readings,
// and nothing of a file's content.
//
// # The station comparison
//
// `TestLiveStations`, the station comparison, asks one `Tracker` for the
// stored modules and another for the stored ships, replays every journal file
// the walk's cap admits through one `commander.State`, and asks it for the
// same two lists at the same clock time, over one reading of the folder (the
// same newest line, taken again at most three times), and checks that each
// pair is equal: the same stored things, each with the same place, station
// name, arrival and engineering, and for a ship the same name and ident; it
// passes with nothing stored, and its line, `live stations:`, holds counts
// only.
//
// TestLiveStations is the station comparison. It asks one Tracker over the
// folder for the stored modules and another for the stored ships, replays
// every journal file the walk's cap admits through one commander.State, and
// asks that State for the same two lists at the same clock time: each pair
// must be equal, the same stored things with the same place, station name,
// arrival and engineering, and for a ship the same name and ident, since the
// two stored questions read every journal file inside the look-back. It judges
// only a taking of one reading, in which the two views and the State read the
// same newest journal line, taken again at most three times; with no list held
// it passes, and its line, which starts "live stations:", says so. Its line
// holds counts only, and a difference names a list, a position and a field.
// Its judge is a pure function of the four lists, which TestLiveStationsLogic
// hands lists built by hand.
//
// # The ship loadout comparison
//
// `TestLiveShipLoadouts`, the ship loadout comparison, asks one `Tracker` for
// the stored ships, then, for each stored ship it answers, a `Tracker` of its
// own, with a reader of its own, `LoadoutOfShip` with that ship's id as its
// first question, one more `Loadout`, and, when that answer knows the ship
// flown and its id, another `LoadoutOfShip` with that id; it replays every
// journal file the walk's cap admits through one `commander.State`, over one
// reading of the folder (every view and the `State` reading the same newest
// line, taken again at most three times), and checks, for every stored ship,
// that its view is of a ship in storage, with the stored ship of the full read
// by id, type code, name and ident, the loadout `State.LoadoutOf` holds under
// the id, whole, or none where the full read holds none, and a draw of
// `commander.NotTheShipFlown`, and that the stored row's rebuy cost and its
// time are the full read's; and that the ship flown asked by its id has the
// same ship, the same loadout but for each module's `PowerMW`, and the same
// capacity as the view of `Loadout`, its draw being `TestLivePower`'s to
// judge. It passes with no list of stored ships, with nothing stored and with
// no sale; it is given the `journal.Options` its readers are made with, and
// its `Logic` test passes Options whose `Wait` returns at once; a difference
// names a position and a field, never an id, a type or a name, and its line,
// `live ship loadouts:`, holds counts only.
//
// TestLiveShipLoadouts is the ship loadout comparison. A question by an id
// reads every journal file inside the look-back, so its answer must not depend
// on how far a walk went. Its line, which starts "live ship loadouts:", holds
// counts only, and a difference names a list, a position and a field, never an
// id, a type or a name.
//
// # Missions and Powerplay
//
// `TestLiveMissions`, the check of the mission rules, replays the folder
// through `commander.State` one event at a time and checks every login's
// mission list against the missions `commander.State.Missions` held for that
// commander just before it: every mission the list names as active or complete
// must have been held, not ended; it sets aside a commander's first list and,
// by itself, a listed mission whose acceptance is in no journal file, and
// reports, without asserting, how many missions were held and not listed,
// since a mission can fail while the player is away.
//
// `TestLivePowerplay`, the check of the pledge rules, replays the folder
// through `commander.State` one event at a time and checks every `Powerplay`
// line against the pledge `commander.State.Pledge` held for that commander
// just before it: a line for a commander held as pledged to a known Power must
// name that Power, and no line that gives a rank and merits may give a rank
// above `gamedata.PowerplayRankOf` of its merits; it reports, without
// asserting, how many lines agreed on the rank and on the merits, how many
// gave a rank below the rule, and how many logins of a pledged commander ended
// with no `Powerplay` line, since the game can change a rank or the merits
// with no line and does not write the pledge at every login; it passes with no
// Powerplay line, and its line, `live powerplay:`, holds counts only.
//
// # Checks that count raw lines
//
// `TestLivePolitics`, the check of the politics decoding, counts the parts of
// the politics the reader gave, and those it could not read, on every place
// event, against the raw place lines of the files the reader read that hold
// the key of each part, `PowerplayState`, `Factions` and `Conflicts`, counted
// from the raw bytes with no decoder, before the read and again after it, the
// read taken again at most three times while a place line was written in
// between; it passes when no part is unreadable and each part was given on as
// many place lines as hold its key, so that a decoder that reads nothing
// cannot pass it, and its line, `live politics:`, holds counts only.
//
// The checks that count raw lines, this one, those of the rebuy cost and the
// ammunition, of the signals, of the crimes, of the trades, of the exobiology
// lines, of the statistics and of the reputation with minor factions, and the
// count of the display texts, read a file's lines by one rule, `wholeRawLines` and
// `rawEvents` in `folder_test.go`: as the reader does, a byte-order mark is
// set aside and only the lines that end in a line end are read, which
// `TestRawLineRule` holds.
//
// `TestLiveRebuyAndAmmunition`, the check of the rebuy cost and the
// ammunition, counts the `ShipSeen` events, those that give a rebuy cost, and
// the modules of them that give `AmmoInClip` and `AmmoInHopper`, against the
// raw `Loadout` lines of the files the reader read that hold the key `Rebuy`,
// and their modules that hold each ammunition key, whatever the value, counted
// from the raw bytes with no decoder, before the read and again after it, the
// read taken again at most three times while a `Loadout` line was written in
// between; it passes when each figure given equals its raw figure, so that a
// value the reader does not give and a line it drops fail it, and with no
// `Loadout` line, and its line, `live rebuy and ammunition:`, holds counts
// only.
//
// # The signal check
//
// `TestLiveSignals`, the check of the signal decoding, counts the
// `SignalDiscovered` events, those that give a name, those of a carrier's type
// and those that give seconds left, against the raw `FSSSignalDiscovered`
// lines of the files the reader read, those of a type on
// `commander.AllSignalTypes` that is not a carrier's whose `SignalName` or
// `SignalName_Localised` is a text that is not empty or only spaces, those of
// a carrier's type and those whose `TimeRemaining` is a number, counted from
// the raw bytes with no decoder, before the read and again after it, the read
// taken again at most three times while a signal line was written in between;
// it passes when each figure given equals its raw figure, `carrier_names`, the
// events of a carrier's type that give a name, is 0 and `incomplete`, the
// events with no address or no type, is 0, and with no signal line; it
// reports, without asserting, `unlisted_types`, the events of a type the list
// lacks, which the symbol check asserts, and `source_keys_on_other_types`, the
// raw lines not of type `USS` that hold a key of a signal source, which the
// state does not keep and a person must then look at; its line, `live
// signals:`, holds counts only, and it reads no carrier's name into anything
// it keeps.
//
// Each figure given must equal its raw figure, no event of a carrier's type
// may give a name, since a carrier's name is another player's, and none may
// lack its address or its type; it passes with no signal line.
//
// # The crime check
//
// `TestLiveCrimes`, the check of the crime and payment lines, counts the
// `CrimeCommitted`, `CrimePaid` and `CrimeRecorded` events the reader gave,
// the lists of jurisdictions they give and the entries of those lists, and the
// values they give of the keys the reader reads, against the raw
// `CommitCrime`, `PayFines` and `PayBounties` lines, the raw `CrimeConfirm`,
// `CrimeBountyPayoff` and `Surrender` lines, the crime lines whose
// `Jurisdictions` holds a JSON array and the entries of those arrays, and the
// keys the reader reads that those lines hold, whatever the value, counted
// from the raw bytes with no decoder, before the read and again after it, the
// read taken again at most three times while such a line was written in
// between; and it replays the folder through `commander.State` one event at a
// time.
//
// It asserts only that each of `crime_lines`, `payments`, `new_events`,
// `lists` and `jurisdictions` equals its raw figure, so that a line the reader
// drops, and a list or an entry it does not give, fail it, and it passes with
// no such line and with lines of older builds alone.
//
// Everything else it reports without asserting, since the game can fine the
// player with no crime line and a line of the current build that differs from
// the community's journal schemas is news for the owner, not a defect to mend
// from a real line: `values` against `raw_values`, a key read whose value was
// not taken; the lists of another shape; the entries of a type other than
// `Faction` or `Power`; the lines of a file of `gamedata.CheckedGameVersion`
// or later, and those of them not read; from the replay, the crime lines that
// added to a row, gave a record or were not read, those whose own fine or
// bounty, above zero, is in no row, the payments that cleared a row or matched
// nothing, and the rows, records and deaths not followed at the end; and
// `unknown_keys`, the keys of those raw lines that its own list lacks, the
// keys the community's journal schemas give the six lines at commit `128c100`,
// which the reader holds no copy of.
//
// It also counts the keys of those raw lines that its own list, the keys the
// community's journal schemas (jixxed/ed-journal-schemas, commit 128c100) give
// the six lines, lacks.
//
// Its line, `live crimes:`, holds counts only; when a key is unknown a second
// line, `live crimes: unknown keys:`, names each one, sorted, as `Event.Key`
// or `Event.Jurisdictions[].Key`, when it is at most 40 characters, each an
// ASCII letter, a digit or `_`, counting and not naming any other, and never
// prints a value of any key.
//
// # The trade check
//
// `TestLiveTrades`, the check of the market trade lines and the station's
// government, counts the `CommodityBought` and `CommoditySold` events the
// reader gave, those that give a display name, the sales that give each of
// the three marks true and the sales whose `AvgPricePaid` is not above 0, and
// the `Docked`, `Located` and `CarrierJumped` events that give a station's
// government, against the raw `MarketBuy` and `MarketSell` lines of the files
// the reader read, those whose `Type_Localised` is a text that is not empty
// or only spaces, the sales whose `BlackMarket`, `StolenGoods` or
// `IllegalGoods` holds JSON `true` and those whose `AvgPricePaid` is a number
// not above 0, and the raw `Docked`, `Location` and `CarrierJump` lines whose
// `StationGovernment_Localised` or `StationGovernment` is a text that is not
// empty or only spaces, counted from the raw bytes with no decoder, before
// the read and again after it, the read taken again at most three times while
// such a line was written in between; and it replays the folder through one
// `commander.State` one event at a time.
//
// It passes when each of its eight pairs is equal, so that a line the reader
// drops and a value it does not give fail it, and with no trade line. It
// reports, without asserting, of the current commander's trades at the end of
// the replay, `station_known`, `station_not_known` and `government_known`: a
// login on foot in a station gives no market, so a trade after it has its
// station not known, and that is the rule, not a fault. Its line, `live
// trades:`, holds counts only, and a failure names a figure and counts, never
// a commodity, a station, a system, a price or any other value of the folder.
//
// # The exobiology check
//
// `TestLiveExobiology`, the check of the exobiology lines, counts the
// `OrganicScanned`, `OrganicDataSold` and `SurfaceSignalsFound` events the
// reader gave, the items of the sale events and the genus entries of the
// mapping events, and the `BodyApproached` events that give a body id,
// against the raw `ScanOrganic`, `SellOrganicData` and `SAASignalsFound` lines
// of the files the reader read, the entries of the raw `BioData` arrays, the
// entries of the raw `Genuses` arrays that are JSON objects whose `Genus` is a
// text of more than spaces, and the raw `ApproachBody` lines whose `BodyID` is
// a whole number not below 0, counted from the raw bytes with no decoder,
// before the read and again after it, the read taken again at most three
// times while such a line was written in between. It counts too the raw
// `ScanOrganic` lines whose `ScanType` is a text that is none of `Log`,
// `Sample` and `Analyse`, compared without regard to case; sorts each sale
// item the reader gave, by `gamedata.SpeciesBySymbol`, as of a value the
// species table confirms, of a species the table holds at another value, or
// of a species it lacks; and replays the folder through one `commander.State`
// one event at a time.
//
// It passes when each of its six pairs is equal, `scan_types_not_known` is 0
// and `values_differing` is 0, so that a line the reader drops, a list entry
// it does not give, a scan type the ledger would ignore and a table value the
// game contradicts fail it, and with no exobiology line. It reports, without
// asserting, `values_confirmed` and `values_not_known`, and, of the current
// commander's ledger at the end of the replay asked with an empty query,
// `bodies`, the bodies listed, `bodies_not_named`, those whose name is not
// known, `unsold`, the analysed runs not sold, and `items_unmatched`, the sale
// items matched to no analysis: a body never named and a sale of an analysis
// before the look-back are the ledger's rules, not faults. Its line, `live
// exobiology:`, holds counts only, under the check's own figure names, and a
// failure names a figure and counts, never a species, a genus, a body, a
// system, a value or any other value of the folder.
//
// # The statistics check
//
// `TestLiveStatistics`, the check of the `Statistics` line, counts the
// `StatisticsListed` events the reader gave, their sections, their figures,
// the values their sections count and do not give, and the values counted
// outside any section, against the raw `Statistics` lines of the files the
// reader read, counted from the raw bytes with no decoder, before the read
// and again after it, the read taken again at most three times while such a
// line was written in between. Of a raw line, a key other than `timestamp`
// and `event` that holds an object is a section, a JSON number in one from
// -9,007,199,254,740,991 to 9,007,199,254,740,991 is a figure, and every
// other value of a section, and of the line, is counted; a name that is blank
// or has more than 80 bytes makes neither a section nor a figure. The check
// writes the two bounds out itself, apart from `commander`'s, and names no
// section and no figure, so one an update adds is counted like any other.
//
// It finds the raw line of each event by its time, and compares every figure
// with the raw digits under the same section and name, as exact decimals:
// `values_changed` counts the figures whose shortest decimal form, which is
// how an answer writes them, is another number, and those the raw line does
// not hold there. It passes when each of its five pairs is equal and
// `values_changed` is 0, so that a line the reader drops, a value it neither
// gives nor counts and a number a `float64` cannot hold fail it, and with no
// `Statistics` line. Its line, `live statistics:`, holds counts only, and a
// failure names a figure of the check and counts, never a section, a figure
// or a value of the folder.
//
// # The faction reputation check
//
// `TestLiveFactionReputation`, the check of the reputation with minor
// factions, counts the factions with a figure on every place event the reader
// gave, `entries`, against the entries of the raw `Factions` arrays whose
// `MyReputation` is a JSON number; and it applies the folder to one
// `commander.State` and counts, of the current commander's record at the end,
// `factions`, and `not_zero`, those whose figure is not 0, against a walk of
// the raw lines with no decoder and no `State`. The walk takes the files in
// the order the reader handed them over and keeps each faction's last figure
// for the commander of the last `Commander` line, setting aside what the
// record's rules set aside: an entry whose name is blank, a place line before
// any `Commander` line and a file of the Legacy galaxy. `current` counts the
// factions of the politics of the system the player is in that have a figure,
// and `current_agreeing` those of them the record gives the same figure for.
//
// The raw place lines and `Commander` lines are counted before the read and
// again after it, and the read is taken again at most three times while one
// was written in between. It passes when each of its four pairs is equal, and
// with no place line. Its line, `live faction reputation:`, holds counts only,
// and a failure names a figure of the check and counts, never a faction, a
// system, a reputation or any other value of the folder. The look-back of 180
// days is the `Tracker`'s, so the check, which reads every file, says nothing
// of it.
//
// # The jump figures check
//
// `TestLiveJumpFigures`, the check of what a jump of a ship depends on, holds
// the figures `commander` gives, the tables of `gamedata` they come from and
// the formula of `jumprange` to the game's own figure. It replays the folder
// through `commander.State` one event at a time, and after each `Loadout` line
// the `State` applied it judges what `State.JumpFiguresOf` gives for the
// line's ship. `lines` counts those lines, and each is in one of six, the first
// that applies:
//
//   - `set_aside`: a figure needed for the range is not known, the line's own
//     among them, or the drive is switched off, or it is engineered and its
//     values give no optimal mass;
//   - `small_tank`: the main tank holds less than one jump's fuel;
//   - `booster_off`: a Guardian FSD booster is fitted and switched off;
//   - `one_source`: the maximum fuel used is the table's and rests on one
//     source;
//   - `engineered`: `jumprange.Max` of the figures is compared with the line's
//     `MaxJumpRange`, and `engineered_agreeing` counts those within one part in
//     100,000;
//   - `stock`: the optimal mass worked out is compared with that of the first
//     such line of the same drive, whatever the ship; `stock_agreeing` counts
//     those within the same, and `stock_drives` the kinds of drive.
//
// An engineered line tests the rows of its drive and booster. A stock line does
// not by itself: its drive's optimal mass is worked out from the line's own
// range with those rows, so the first such line of a drive always agrees, and a
// wrong fuel power or multiplier moves the mass of every later one alike.
//
// `held` counts the engineered and stock lines whose ship already had a loadout
// held. The optimal mass and the maximum fuel held just before such a line are
// compared with those just after it: `held_not_known` counts the lines before
// which either was not known, and `held_agreeing` the others on which both
// agree. `rolled` counts the held lines with a roll on the drive since the
// ship's line before.
//
// It passes when `engineered_agreeing` equals `engineered`, `stock_agreeing`
// equals `stock`, and `held_agreeing` and `held_not_known` add up to `held`,
// and when `engineered`, `stock` and `rolled` are each above 0, since the rule
// was otherwise not tested. It reports `set_aside`, `small_tank`,
// `booster_off`, `one_source` and `held_not_known` without asserting: the
// player can bring each about in one evening, and nothing has measured the
// game's figure for a small tank, a booster switched off or an ordinary drive
// of class 8. Its line, `live jump figures:`, holds counts only, and a failure
// names a figure of the check and counts, never a ship, a drive or a value.
// Its Logic test also asks `Tracker.JumpShip` through the real reader, over a
// folder built by hand.
//
// # The cross-check
//
// `TestCrossCheck`, behind `-network`, fetches FDevIDs, coriolis-data and EDSY
// into memory, read-only, and compares the module table, the stock power plant
// table, the frame shift drive table, the Guardian FSD booster
// table, the materials table, the engineers table, the table of who works on
// what, the blueprints table, the experimental effects table and the rank
// names table with them, apart from the accepted differences `gamedata` lists;
// the rank names are compared with FDevIDs' six rank files, which have none
// for the mercenary and exobiologist ladders, so those two are not compared.
//
// Its subtest `frame_shift_drives` compares the fuel power, the fuel multiplier
// and the maximum fuel per jump of every drive with coriolis-data and EDSY, and
// fails on a drive code of FDevIDs' `outfitting.csv` that the table lacks. A
// drive a source has no figures for must be one the table marks as resting on
// one source; when a source gains such a drive, it is compared like any other
// and named in the log. It passes over the pre-engineered drives that
// coriolis-data lists under the ordinary drive's code, over its entry that is
// no drive, and over EDSY's lines that are commented out, whose blanks are
// never read as 0. The neutron star's factor is in neither source and is not
// compared. `guardian_fsd_boosters` compares each booster's bonus with the same
// two. The line of each ends as that of `power_plants` does, with
// `edsy_compared`, and that of the drives with `fdevids_codes` after it.
//
// TestCrossCheck compares gamedata's tables with public sources the project
// may read but not copy, fetched into memory and never written: one subtest
// for each table that has such a source. It reads no journal. Its comparisons
// are functions over the fetched bytes, and TestCrossCheckLogic hands them
// sources built by hand, without the network.
//
//	go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network
//
// # Logic tests
//
// Each of these checks but `TestLiveRead` and `TestLiveTracker` has a test
// named for it with `Logic` at the end, run without a flag on hand-built
// folders or made-up data, that shows it can fail.
//
// TestLiveVessels and TestLivePlace are live comparisons too, and so are
// TestLiveRanks, TestLiveMissions, TestLiveStoredShips, TestLivePower,
// TestLiveStations, TestLiveShipLoadouts, TestLivePowerplay, TestLivePolitics,
// TestLiveSideFiles, TestLiveRebuyAndAmmunition, TestLiveSignals,
// TestLiveCrimes, TestLiveTrades, TestLiveExobiology, TestLiveStatistics,
// TestLiveFactionReputation, TestLiveJumpFigures, TestReplayMaterials,
// TestReplayStoredModules and the recipe, roll and synthesis replays. Each of
// these is a function over a journal folder, which the flagged test hands the real folder, and which a test named
// for it with Logic at the end hands folders built by hand, one matching and
// one with each thing it looks at planted wrong, without a flag. A comparison
// that looks at nothing cannot pass its Logic test.
//
// # The privacy guard
//
// `TestGuard`, the privacy guard, reads the personal values from the raw
// journal lines by their keys, and searches every file of the checkout that
// git does not ignore, and the message of every commit on the branch that is
// not on `origin/main`, for each of them; it blanks the repository's own
// address first, and reports where a value is, never the value. Its tests
// print counts only, and a failure about the folder names its problem, never
// its path. The guard's logic is tested with no flag, on made-up values in a
// temporary git repository.
package livecheck
