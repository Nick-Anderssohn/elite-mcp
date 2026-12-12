// Package livecheck holds the checks that need what the default test run
// does not touch: the real journal folder of the PC the tests run on, and
// the network.
//
// Everything lives in its test files, as in archtest, and nothing imports
// it. A test that reads the real journal folder runs only with the test flag
// -journal, and a test that uses the network only with -network; without its
// flag a test reports as skipped:
//
//	go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations|Powerplay|Politics|SideFiles|RebuyAndAmmunition|ShipLoadouts|Signals|Crimes)$' -v -args -journal
//	go test ./internal/livecheck -run '^TestReplay(Recipes|Rolls|Materials|Loadout|StoredModules|Synthesis)$' -v -args -journal
//	go test ./internal/livecheck -run '^TestGuard$' -v -args -journal
//	go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network
//
// TestLiveTracker asks the Tracker for the player's status over the real
// folder. TestLiveSymbols checks that every material, module code, stock
// power plant, star class, engineer id, blueprint, experimental effect and
// pilot rank the real journals write is in gamedata's table for it, that the
// legal state of Status.json is one of the words commander lists, and, in its
// list material_names, that every display name the game's full lists of
// materials give a material the table holds is the table's name for it,
// character for character, with no "s" dropped; it prints the symbol of a
// material whose name differs, never the display name; and, in its list
// signal_types, that the type of every signal line the reader decoded is on
// commander.AllSignalTypes, compared as written, case and all, printing a
// type the list lacks as the game wrote it, a word the game defines and no
// player types. It also logs one line,
// live symbols display_texts:, which no test asserts: for each of the four
// display texts the reader gives beside a plain value (a station's name, a
// listed mission's name, a conflict's stake and a modified value given as
// text), the twins of the raw lines that hold a text, counted with no
// decoder of journal, and the display texts in the events the reader gave.
// Its check is a function over a journal folder, with a Logic test of its
// own. TestLiveEngineers checks the merge rule of
// engineer progress: it replays every journal file through commander.State,
// one event at a time, and compares each login's engineer list with the
// progress the State held for that commander just before it, rank for rank
// and engineer for engineer, setting aside each commander's first list.
// TestLiveRanks checks the rank rules the same way: each login's list of
// pilot ranks against the ranks the State held for that commander just before
// it, ladder for ladder, setting aside each commander's first list.
// TestLiveMissions checks the mission rules the same way: each login's list
// of missions against the missions the State held for that commander just
// before it, requiring every mission the list names as active or complete to
// have been held, setting aside each commander's first list and each listed
// mission whose acceptance is in no journal file, and reporting without
// asserting the missions held and not listed.
// TestLiveStoredShips checks the stored-ship rules the same way: each list of
// stored ships the game wrote against the ships the State held for that
// commander just before it, judged at the list's time, by ship id and by
// market or in transit, setting aside each commander's first list.
// TestLivePower is the power comparison. It asks one Tracker over the folder
// for the loadout alone, and a second one for the unclaimed vouchers, which
// walks further back, and then for the loadout: the two views must agree on
// whether the draw is known, why not, and whether it is stale, since an
// answer does not depend on what was asked before; and where the draw is
// used and not stale, each module's figure from ModulesInfo.json must be
// within 0.005 MW of its engineered power draw. It judges only a pair of
// views of one reading: both read the same newest journal line, and the
// power file's own time, read before the first question and after the last,
// did not change. A pair that is not is taken again, at most three times;
// after that it passes, and its line says so. Whether or not a pair was
// judged, it fails when any reading it takes of the power file is
// commander.SideUnusable, whole and refused by the reader, or a view warns of
// one. Its line, which starts "live power:", holds counts only, among them
// another_ship, 1 when the draw is left out because the journals show the file
// was written while the player's ship was another, unusable, and
// without_figure, the modules the file of the judged pair lists with no
// figure. Its judge is a pure function of the two views, which
// TestLivePowerLogic hands views built by hand. Its readers are made with the
// journal.Options it is given, a reader for each Tracker, and its Logic test
// passes Options whose Wait returns at once.
// TestLiveSideFiles is the side-file check. It reads the four side files,
// Status.json, ModulesInfo.json, NavRoute.json and Cargo.json, through
// journal, and fails when one is commander.SideUnusable: whole, and refused
// by the reader. A file that is not ready is read again, at most three
// readings of the four files in all, and fails the check when it is still not
// ready on the last; an absent file passes. Its line, which starts "live side
// files:", gives each file's state on the last reading in the check's own
// four words, absent, present, not_ready and unusable, and the number of
// readings, and nothing of a file's content. Its readers are made with the
// journal.Options it is given, and TestLiveSideFilesLogic, on folders built by
// hand, passes Options whose Wait returns at once.
// TestLiveStations is the station comparison. It asks one Tracker over the
// folder for the stored modules and another for the stored ships, replays
// every journal file the walk's cap admits through one commander.State, and
// asks that State for the same two lists at the same clock time: each pair
// must be equal, the same stored things with the same place, station name,
// arrival and engineering, and for a ship the same name and ident, since the
// two stored questions read every journal file inside the look-back. It
// judges only a taking of one reading, in which the two views and the State
// read the same newest journal line, taken again at most three times; with
// no list held it passes, and its line, which starts "live stations:", says
// so. Its line holds counts only, and a difference names a list, a position
// and a field. Its judge is a pure function of the four lists, which
// TestLiveStationsLogic hands lists built by hand.
// TestLiveShipLoadouts is the ship loadout comparison. It asks one Tracker
// over the folder for the stored ships, then, for each stored ship it
// answers, a Tracker of its own, with a reader of its own, LoadoutOfShip
// with that ship's id as its first question, one more Tracker Loadout, and,
// when that answer knows the ship flown and its id, another LoadoutOfShip
// with that id. It replays every journal file the walk's cap admits through
// one commander.State, and checks, for every stored ship, that the view is of
// a ship in storage, with the stored ship of the full read by id, type code,
// name and ident, the loadout the State holds under the id, whole, or none
// where the State holds none, and a draw of commander.NotTheShipFlown, and
// that the stored row's rebuy cost and its time are the full read's; and that
// the ship flown asked by its id has the same ship, the same loadout but for
// each module's PowerMW, and the same capacity as the view of Loadout, its
// draw being TestLivePower's to judge. A question by an id reads every
// journal file inside the look-back, so its answer must not depend on how far
// a walk went. It judges only a taking of one reading, in which every view
// and the State read the same newest journal line, taken again at most three
// times; it passes with no list of stored ships, with nothing stored and with
// no sale. Its line, which starts "live ship loadouts:", holds counts only,
// and a difference names a list, a position and a field, never an id, a type
// or a name. Its readers are made with the journal.Options it is given, and
// TestLiveShipLoadoutsLogic, on views built by hand and on a folder built by
// hand, passes Options whose Wait returns at once.
// TestLivePowerplay checks the pledge rules the same way as TestLiveRanks:
// each Powerplay line the State applied, for a commander it held as pledged
// to a known Power just before it, must name that Power, and no Powerplay
// line may give a rank above gamedata.PowerplayRankOf of its merits. It
// reports, without asserting, how many lines agreed on the rank and on the
// merits, how many gave a rank below the rule, and how many logins of a
// pledged commander ended with no Powerplay line, since the game can change a
// rank or the merits with no line and does not write the pledge at every
// login. TestLivePolitics checks the decoding of the politics of the place
// lines: it counts the parts the reader gave, and those it could not read,
// against the raw place lines that hold the key of each part, counted from
// the raw bytes with no decoder, before the reader reads the folder and again
// after it, taken again at most three times while a place line was written in
// between. No part may be unreadable, and each part must be given on as many
// place lines as hold its key. TestLiveRebuyAndAmmunition checks the same way
// that the reader takes from the Loadout lines what they hold: it counts the
// ShipSeen events, those that give a rebuy cost, and the modules of them that
// give AmmoInClip and AmmoInHopper, against the raw Loadout lines that hold
// the key Rebuy and their modules that hold each ammunition key, whatever the
// value, counted from the raw bytes with no decoder, before the reader reads
// the folder and again after it, taken again at most three times while a
// Loadout line was written in between. Each figure given must equal its raw
// figure, so a value the reader does not give, and a line it drops, fail it;
// a folder with no Loadout line passes. Its line, which starts "live rebuy and
// ammunition:", holds counts only.
// TestLiveSignals checks the decoding of the signal lines the same way: it
// counts the SignalDiscovered events, those that give a name, those of a
// carrier's type and those that give seconds left, against the raw
// FSSSignalDiscovered lines, those of a listed type that is not a carrier's
// whose SignalName or SignalName_Localised is a text that is not empty or
// only spaces, those of a carrier's type and those whose TimeRemaining is a
// number, counted from the raw bytes with no decoder, before the reader reads
// the folder and again after it, taken again at most three times while a
// signal line was written in between. Each figure given must equal its raw
// figure, no event of a carrier's type may give a name, since a carrier's
// name is another player's, and none may lack its address or its type; it
// passes with no signal line. It reports, without asserting, the events of a
// type the closed list lacks, which the symbol check asserts, and the raw
// lines not of type USS that hold a key of a signal source, which say that a
// person must look. Its line, which starts "live signals:", holds counts
// only.
// TestLiveCrimes checks the decoding of the crime and payment lines the same
// way: it counts the CrimeCommitted, CrimePaid and CrimeRecorded events the
// reader gave, the lists of jurisdictions they give and the entries of those
// lists, against the raw CommitCrime, PayFines and PayBounties lines, the raw
// CrimeConfirm, CrimeBountyPayoff and Surrender lines, and the crime lines
// whose Jurisdictions holds a JSON array and its entries, counted from the
// raw bytes with no decoder, before the reader reads the folder and again
// after it, taken again at most three times while such a line was written in
// between. Each of those five figures must equal its raw figure, so a line
// the reader drops, and a list or an entry it does not give, fail it; it
// passes with no such line, and with lines of older builds alone. Everything
// else it only reports: the values the events give of the keys the reader
// reads against the raw lines that hold those keys, the lists of another
// shape, the entries of a type other than Faction or Power, the lines of a
// file of gamedata.CheckedGameVersion or later, and, from a replay through
// commander.State one event at a time, the crime lines that added to a row,
// gave a record or were not read, those whose own fine or bounty is in no
// row, the payments that cleared a row or matched nothing, and the rows,
// records and deaths not followed at the end; for the game can fine the
// player with no crime line, and a line of the current build that differs
// from the community's journal schemas is news for the owner. It also counts
// the keys of those raw lines that its own list, the keys the community's
// journal schemas (jixxed/ed-journal-schemas, commit 128c100) give the six
// lines, lacks. Its line starts "live crimes:" and holds counts only; when a
// key is unknown, a second line, "live crimes: unknown keys:", names each one
// that is at most 40 characters of ASCII letters, digits and underscores, as
// Event.Key or Event.Jurisdictions[].Key, and never a value.
// TestReplayStoredModules is the stored-module replay: each list of stored
// modules the game wrote is compared as a whole with the modules the State
// held for that commander just before it, with transit judged at the list's
// time, setting aside each commander's first list, the engineering of a
// module held as not known, and the place of a module in transit whose fetch
// was not held.
// TestReplayMaterials is the materials replay: it replays every journal file
// through commander.State, one event at a time, and compares each full list
// of materials the game wrote, material for material, with the counts the
// State held for that commander just before it, setting aside each
// commander's first list. The game writes no journal line for the materials
// of a Powerplay rank reward, so for a commander the State says had a
// Powerplay line applied since the list before, a count the list holds above
// the one held is an unlogged gain: it is counted, in the line's
// unlogged_gain_lists and unlogged_gains, and the list still matches, by the
// owner's decision of 2026-12-06. A count below the one held, or a material
// held and not listed, still disagrees.
// TestReplayLoadout is the loadout replay: it replays every journal file
// through commander.State, one event at a time, and compares each loadout
// line the game wrote with the loadout the State held for that ship just
// before it, slot by slot, leaving out only what the State holds as not
// known since a change, the cosmetic slots, and each ship's first line. It
// compares a modified value given as text by its plain text, and no display
// text, and compares neither the rebuy cost nor the ammunition, which no line
// reports between two loadout lines.
// TestReplayRecipes is the recipe replay: it compares what every engineering
// roll spent, the whole list, with the recipe gamedata's tables give its
// blueprint and grade or its experimental effect, setting aside only a roll
// with no agreed recipe. TestReplayRolls is the roll replay: it replays every
// journal file through commander.State and checks that each roll of a
// blueprint raised the module's progress by engineering.RollStep for the rank
// the State held with the roll's engineer, within
// engineering.ProgressTolerance, setting aside only an effect roll, a roll on
// a full grade, on a slot whose engineering was not known, or with an
// engineer whose rank was not held. TestReplaySynthesis is the synthesis
// replay: it compares what every synthesis spent, by material symbol in
// normal form with the counts of one symbol added up, with the ingredients
// of the recipes of gamedata's synthesis table, which holds no journal names,
// and counts each line in exactly one of four: matched, when the spend
// equals a recipe's ingredients, once however many recipes it equals;
// not_in_table, when no recipe has its materials together; in_doubt, when
// recipes have its materials in other counts and one of them is in doubt;
// and differing, when they do and none is. It fails when a line is
// differing, and for nothing else: the table is known to be incomplete, so a
// line it lacks is counted, never a failure. It passes with no synthesis,
// and its line, which starts "replay synthesis:", holds counts only.
// TestLiveVessels and TestLivePlace are
// live comparisons too, and so are TestLiveRanks, TestLiveMissions,
// TestLiveStoredShips, TestLivePower, TestLiveStations, TestLiveShipLoadouts,
// TestLivePowerplay, TestLivePolitics, TestLiveSideFiles,
// TestLiveRebuyAndAmmunition, TestLiveSignals, TestLiveCrimes,
// TestReplayMaterials, TestReplayStoredModules and the recipe, roll and
// synthesis replays. Each of these is a function over a journal folder, which the flagged test hands the real
// folder, and which a test named for it with Logic at the end hands folders built by hand, one matching and one
// with each thing it looks at planted wrong, without a flag. A comparison that looks at nothing cannot
// pass its Logic test.
//
// The journals are private. A test here prints counts and nothing else: no
// name, no line and no value from a journal, in a log line or in a failure.
// The one exception, approved by the owner on 2026-12-05 (docs/decisions.md),
// is a check that finds a game code its table lacks, which may print that
// code and nothing else of its line. One more, by the plan of cycle 33, is
// the name of a key of a crime or payment line that TestLiveCrimes's list of
// keys lacks, never its value. No test prints the path of the real
// journal folder, which holds the Windows account name: a failure about the
// folder names its problem, never its path.
//
// The owner may be playing while a test runs, so the folder can grow under
// it. A test takes one reading of the folder and checks that reading against
// itself.
//
// TestCrossCheck compares gamedata's tables with public sources the project
// may read but not copy, fetched into memory and never written: one subtest
// for each table that has such a source. It reads no journal. Its
// comparisons are functions over the fetched bytes, and TestCrossCheckLogic
// hands them sources built by hand, without the network.
//
// TestGuard is the privacy guard. It reads the personal values from the raw
// lines of the real journals by their keys, and searches every file of the
// checkout that git does not ignore, and the message of every commit on the
// branch that is not on origin/main, for each of them. It reports where a
// value was found, never the value. Its own logic is tested on made-up values
// in a temporary git repository, with no flag.
package livecheck
