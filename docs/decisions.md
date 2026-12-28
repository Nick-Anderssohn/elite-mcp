# Decisions

What the project owner has decided that still binds new work. **Do not reopen these.** Each entry keeps its date. A heading that another file quotes keeps its old wording, so some headings name the occasion of a decision rather than its subject. Where a later decision replaced an earlier one, only the rule in force is kept, and it says what it replaces.

Slimmed on 2026-12-13: what served only a finished cycle was dropped (what one plan set chose for itself, decisions already built whose rule now lives in the code and its package doc comments, the history of how a figure was reached, superseded decisions, and the records of runs and reviews). Git keeps the full record: `git show 2ee39ee:docs/decisions.md`. What is true of the code now is in the package doc comments (`go doc -all ./internal/<package>`), `docs/features.md` and the code; the research is in `docs/research/`.

**When a finished run is recorded, the dated section of its plan set is trimmed in the same change** (the owner, 2026-12-27). A rule that still binds moves to its permanent place: `CLAUDE.md` when it binds the whole project, the package's doc comment when it binds one package, and otherwise its subject in this file. The rest is deleted, and git keeps it. Search the repository for the section's heading first, so that nothing points at what is gone.

Order: standing rules by subject, then the plan sets whose decisions still stand, then the newest sections by date, then open items.

## Scope and purpose

From 2026-12-02 (project framing and interview, round 1):

- **Name:** `elite-mcp` (the local folder is `inara-mcp` and stays that way).
- **Purpose:** a local MCP server so Claude can answer Elite Dangerous questions during play, replacing two manual habits: running filtered searches on Inara by hand, and pasting screenshots of inventory into chat.
- **Inara itself is out of scope.** Its API is write-oriented (pushing commander data in) and exposes no search, market, station or body data, and the site blocks automated access. We will not call Inara's write endpoints and will not scrape the site. The same kinds of data come from other community sources (see `docs/research/data-apis.md`, in git at `2ee39ee`).
- **Two capability areas:** filtered searches backed by public community APIs; player state read from the local journal files.
- **Where it is used:** the Claude desktop app on the same gaming PC (Windows 11). No phone or second-device access required.
- **Audience:** build for the owner first, open source later: configurable paths, licence, install instructions, clean enough to publish.

### 2026-12-02 — Build fresh in Go; folder name stays

- **Build, not adopt.** We will not use or contribute to `pilotso11/ed-mcp`. This project is a fresh Go implementation.
- **`pilotso11/ed-mcp` is a reference.** Read it to learn how to do specific things, such as making API calls to Spansh and the journal edge cases it handles. It is MIT-licensed: learning from it needs nothing, but if any code or fixtures are copied, credit it and keep its licence notice.
- **Language: Go.** The MCP SDK is the official `github.com/modelcontextprotocol/go-sdk`, v1.9.0 (interview, round 3), with a recover layer, because the SDK does not recover handler panics.
- **The local folder stays `inara-mcp`.** Only the GitHub repo needs the name `elite-mcp`.

### 2026-12-04 — Interview, round 4: the high-level plan's decisions

Kept: the answers that still bind. (Rows 2, the first five search tools, and 10, the first question list, are done.)

| # | Question | Answer |
|---|---|---|
| 1 | Is Spansh the only data source in milestone 1? | **Yes, Spansh only.** No Ardent or EDSM fallback yet. *Confirmed for every search on 2026-12-11: Spansh stays the only source of the searches; EDSM stays out ("The plan set from cycle 30", point 4).* |
| 3 | Are search results cached? | **No.** Lookups only (system names, Spansh's value lists), in memory. |
| 4 | Does the server test Spansh at start-up? | **No. Check at first use.** |
| 5 | Do build cycles call the real Spansh? | **Yes**, in the cycles that add Spansh requests. If Spansh is unreachable the cycle stops; agents may not change code to make a live test pass. |
| 6 | How many runs? | **One run, with the owner's check at the end.** The owner's words: "One run, check at the end - but we must make sure the validation section of each pr cycle plan is VERY thorough. test should be very thorough as well. this should be quite doable for this type of work since there is no frontend that I need to judge". |
| 7 | What does the User-Agent header say? | **`elite-mcp/<version>` only.** *Replaced on 2026-12-23: it also gives the repository's address ("The open-source release", point 3).* |
| 8 | How is the server configured? | **Command-line flags only.** |
| 9 | When are the licence, install guide and `.mcpb` package done? | **In an open-source milestone after milestone 2.** *The licence was chosen on 2026-12-05 (Apache-2.0, "The reference tables: seven decisions", decision 3); the install guide and the `.mcpb` package on 2026-12-23 ("The open-source release", point 2).* |

### 2026-12-05 — More features, from a play session

Kept: the scope these decisions set.

- **A table of stock power plant capacities is bundled** (decision 2): "About 40 rows, one per class and rating, so the server can show power used against power available." *The rest of that answer, which kept every other module figure out, was dropped by the owner on 2026-12-26.*
- **"Jumps between two systems" goes as far as the distance and the least possible jumps, at a given range** (decision 3): that is `system_distance`. *A real route is `plan_route`'s, by the entry of 2026-12-26, "The route plotter, `plan_route`"; until then Spansh's route plotters stayed out.*
- **Still out of scope:** game mechanics, the current meta and damage calculations.

What later plan sets left out, with why, is in their sections below ("Not planned").

## Sources, tables and licence

### 2026-12-05 — The reference tables: seven decisions

The tables are the game facts the journal does not hold. Each question was put to the owner with a recommendation.

| # | Question | The owner's choice |
|---|---|---|
| 1 | How the server gets its tables | **Own tables**, in the project's own format, compiled into the binary, seeded only from sources whose compilers allow copying: EDDI and EliteDangerousCore (Apache-2.0) and EDEngineer (MIT). Not bundling unlicensed community files, and not downloading at run time. |
| 2 | What fills the gaps those sources leave | **Agreed facts.** The rows are written by hand, from plain facts that several independent sources agree on. No file is copied. FDevIDs, coriolis-data, EDSY and the community wiki are read and used to cross-check only. In-game checks only where sources disagree. |
| 3 | The project's licence | **Apache-2.0** for the whole project, with LICENSE and NOTICE files. |
| 4 | The 2026 Operations blueprints | **In the first version, marked unsure.** |
| 5 | The 10 newer Thargoid-war materials | **In, marked unsure** where sources disagree on grade or cap. |
| 6 | How many rolls an engineering plan assumes | *Replaced the same day by one total with a note: see "The test with the game running".* |
| 7 | How much checking in the game | **A short checklist**, done with the game-running test (`docs/research/live-game-test.md`, in git at `2ee39ee`). |

What each choice binds:

- **1 and 2 together.** Copied material comes only from the three licensed sources. Everything else is a fact written by hand that at least two independent sources give alike. A value the sources dispute is settled by what most of them and the current wiki say, and the answer marks it as in doubt.
- **3, the NOTICE file.** It credits EDDI, EliteDangerousCore and EDEngineer and keeps their licence notices. It says that Elite Dangerous game data belongs to Frontier and is not covered by the project's licence, and that the project is not affiliated with or endorsed by Frontier.
- **4, how "marked unsure" is carried out.** A row is written only for a value that coriolis-data and EDSY both give and agree on. A grade where they differ, or where one has a gap, gets no recipe, and the answer says so. Every answer about these blueprints carries a warning that the recipe and the name are unconfirmed. The first real journal line that shows one of these blueprints confirms or corrects the names. The risk the owner accepted: a wrong recipe, or a name that never matches the journal, until that line is seen.
- **5.** For a material whose grade or cap is disputed, the server never clamps the count to a cap, so a wrong cap cannot change a count.

None of this settles Frontier's own rights in the game facts, and none of it is legal advice. The research found no Frontier document that permits redistributing game data; every established tool bundles it with a credit. Asking Frontier's community team for its position stays open to the owner (see "Open items").

Later rules on sources, in their own sections below:

- A new table is copied only from EDDI, EliteDangerousCore or EDEngineer, as `NOTICE` says; a rule of the game that no source settles is not built, and the tool says what is not known; synthesis is built on EDEngineer's recipes alone; the community's journal schemas are trusted for a key's name, place and type only ("The plan set from cycle 30: scope, privacy and sources").
- New module rows may come from EDDI's `develop` branch before a second source confirms them, with names as Frontier's update notes write them ("The journal of the new build: what changes").
- A rule about the game written in the server's own code, from facts Frontier states or several community sources agree on, is not copied material ("Powerplay, the current system's politics and reputation: what is built").

## Privacy

The repository rule is in `CLAUDE.md`: no commander name, account id, ship name, visited system or real journal line in code, fixtures, docs or commit messages. Beside it:

- **Which player-chosen names a state tool may return, and the account id:** "Milestone 2: two decisions before the plan", decision 2, below.
- **A ship's ident counts as a personal value** (2026-12-06), whether the player's own or the one the game gave the ship: on the build PC the idents the game gave start with the first two letters of the commander's name.
- **The pledge stays out of the repository** (2026-12-10): which Power the owner is pledged to, their rank and their merits are never written into the repository, a plan, a fixture or a commit, and a fixture names a Power that does not exist in the game.
- **What may be sent to Spansh:** the entry of 2026-12-26, below.
- **The real journals in tests, the guard, and what a check may print:** under "Testing", below.

### 2026-12-26 — Anything may go to Spansh, unless it can identify the player

The owner: "it sounds like we are being way too strict about what can go to spansh. let's change the rule so that it is fine to send anything to spansh, so long as it is not PII or could identify the individual user."

This replaces the closed list of 2026-12-11, under which the player's system and pledged Power were the only values from the journal that went there. What it binds, as read when it was written down:

- **A tool may send any game value it needs,** from the journal files too, such as a ship's jump range, without a new decision each time.
- **Never sent:** the commander's name, the account id, and any name or ident the player or the game gave to something of the player's own, such as a ship, a fleet carrier or a squadron.
- **Unchanged:** an answer says which value it took from the journal files, and `README.md` ("What leaves your PC") and `docs/tools.md` list what is sent. Both change with the tool that sends something new.

### 2026-12-05 — Milestone 2: two decisions before the plan

| # | Question | The owner's choice |
|---|---|---|
| 1 | How are older journals read, for state the current session's journal does not hold? | **A walk back when asked.** On the first state question after the server starts, the files are read from newest to oldest until each item is found, up to a cap. The result is held in memory only. No background index, no cache file. |
| 2 | Which player-chosen names may a state tool return to the model? | **The ship's name and ident, and the commander's name.** |

What decision 1 binds:

- **No goroutine and no cache on disk.** Several server processes share nothing; each does its own walk.
- **A cap, and an honest answer past it.** An item not found inside the cap is reported as not found in the files read, never as empty.
- **The files of the walk are read behind the journal adapter**, so a background index could replace that reading later without a change to any tool.

What decision 2 binds:

- **A state tool may return the commander's name, each ship's name and each ship's ident.** They are returned as fields from the explicit list a tool owns, like every other field; the rule that no raw journal line reaches the model is unchanged.
- **The account id (the `FID`) is never returned** and never written to the log. The server uses it only to keep two commanders apart.
- **The repo rule is unchanged.** No commander name, ship name or ident from a real journal enters code, fixtures, docs or commit messages. Fixtures use made-up names.
- Each tool that returns one of these names says so in its description, so a user can see what leaves the PC.

## Testing, and what a check may print

### 2026-12-05 — Milestone 2: the plan's decisions

Kept: decisions 2 to 4 (decision 1, one run for milestone 2, is done).

| # | Question | The owner's choice |
|---|---|---|
| 2 | Is the fleet carrier built in milestone 2? | **No.** The carrier is added when there is a real journal line to build and test against: the account has none. |
| 3 | May the unattended build test against the real journal folder on the build PC? | **Yes, with the guard.** |
| 4 | Is a table of module names bundled? | **Yes, names only.** |

- **3.** Build agents run read-only tests over the real journals in each cycle's Validation. The tests print counts only, never a value from a journal; the live test of a state tool is built so that it cannot print an answer, and a test proves that. A guard test reads the commander's name, the account id and every ship name and ident out of the real journals and fails the cycle if any appears in any file of the working tree or in a commit message of the branch; it reports the file and line, never the value, and a hit stops the cycle for the owner. The risk the owner accepted: an agent that debugs a failing live test sees real lines in its own session. The repo rule is unchanged and is in the run's notes.
- **4.** The table holds no figures.

### 2026-12-05 — Milestone 2: a live check may print an unknown game code

A journal check prints counts only, with these exceptions, each the owner's (the list `internal/livecheck`'s doc comment keeps):

- **A game code a table lacks** (2026-12-05: "Yes, allow it."), so that its row can be added. A game code is a symbol the game defines and no player types: a module code, a star class, a material symbol, a blueprint or effect symbol, an engineer's id, a rank's ladder and number. A table cross-check, which reads no journal, prints the code of a row that is unknown or that differs from the outside source.
- **A legal state word its list lacks** (2026-12-06, with the plan of cycle 22): a legal state is a word the game defines and no player types. Nothing else of `Status.json` may be printed.
- **The symbol of a material the table holds whose display name in the journal differs from the table's name** (2026-12-06, with the plan of cycle 23). The display name is never printed.
- **A signal type word its list lacks** (2026-12-11, with the plan set from cycle 30, for cycle 32).
- **The name of a key of a crime or payment line that its list lacks, never a value** (2026-12-11, with the plan set from cycle 30).

What may not be printed: anything else of the line the code stood on, and every other journal value. Every other live test still prints counts only, and the privacy guard is unchanged.

### 2026-12-06 — The materials replay and a gain the game does not log

The game writes no journal line for the materials of a Powerplay rank reward, so the server's counts are then below the game's until the next login writes a new full list.

- **The replay allows a gain the game did not log, for a pledged commander** ("we'll go with rule 1"). When a Powerplay line of the commander lies between two full lists, a material the later list holds above the count the server held is counted as an unlogged gain and does not fail the replay. A count the server held above the list's still fails. A commander with no Powerplay line between the two lists is compared exactly, as before. Since every login of a pledged commander writes a `Powerplay` line, the rule covers every session of a pledged commander.
- **What it costs, accepted.** For a pledged commander the replay no longer catches a gain the server's own rules missed.
- **The replay says how many.** Its count line gains the number of lists with an unlogged gain and the number of such materials, so a rise is seen.
- **It is the owner's change to section 11 of `docs/plan-milestone-2.md` (in git at `2ee39ee`)**, which an agent may not make by itself; no other replay has the rule, and it may not be widened.
- **An answer warns only when the Powerplay rank rose since the list** ("Option 1"). `materials`, `engineering_plan` and `material_trade` then warn that the materials of a rank reward claimed since are not in the counts, and say that going to the main menu and back refreshes them. The three descriptions also say, always, that the game writes no line for those materials.

Also under testing: build cycles call the real Spansh, and agents may not change code to make a live test pass ("Interview, round 4", decision 5); the live checks fail on a whole side file the reader refuses ("The power file: no figure, a file the server cannot use, and another ship's file"); a plan review does no trial build (under "How work is done").

## How the server answers and words things

- **The server never maps one word to another** (2026-12-06, said of the game's legal state words). The game's words for a Power, a faction, a state and a government are passed on unchanged (2026-12-10, "Powerplay, the current system's politics and reputation: what is built").
- **The server instructions may be up to 4,089 characters, and say what kinds of questions the server answers, by area, without naming every tool** (2026-12-12, "The plan set from cycle 38: trade and smuggling", point 2; 2026-12-13, "The plan set from cycle 42: exobiology", point 5). This replaces the limits of 3,000 (cycle 12), 3,600 (2026-12-10) and 4,000 (2026-12-11).

### 2026-12-05 — The test with the game running

- **Every side file is read with a retry.** The owner's words: "we should probably have the retry logic for all files that our code reads". So one shared read routine treats an empty or unparsable side file as "not ready yet" and tries again, and no tool has its own copy of that rule. *A side file that is whole and that the server cannot use has its own state since 2026-12-11 ("The power file: no figure, a file the server cannot use, and another ship's file").*
- **One total, with a note** (replaces the two totals of decision 6 of "The reference tables: seven decisions"). One roll does not unlock the next grade, and the unlock mark is known only as a range.
  - **Every engineering plan answer shows one total: the full path**, every grade up to the target finished. It is an exact count, worked out from the player's rank with the engineer. *Changed on 2026-12-25: the count includes the rank rising along the way and is then marked an estimate ("The plan set from cycle 45", point 7).*
  - **A note goes with it:** the game may let the player move up one roll early on a grade that takes four or five rolls.
  - If the exact mark is ever measured, the note can become a number. Until then the answer claims only what was measured.

### 2026-12-06 — The tuning cycle

- **Every state tool says how a value is refreshed, in one way** ("yes add it"). A warning that a part may be out of date ends with what the player can do, in the words `not_known` already uses for that part; one sentence says so in every state description and one in the server instructions.
- **The power-draw check:** the server reads the journals back to the time the power file was written, so `draw_is_stale` is decided by what the journals show. **A power file written in another vessel is told by the ship's power plant:** a file that is not stale is used only when it lists the power plant the loadout holds. *One part of this decision, that a file from before a change of ship is stale and still used, was taken back on 2026-12-11 ("The power file: no figure, a file the server cannot use, and another ship's file").*

### 2026-12-08 — A name a list lacks is refused, with the names to choose from

- **The searches read a name as typed.** A typed name finds a name of a list of Spansh's only when the two are equal once case, spaces and punctuation are set aside. The server never searches for a name the caller did not write. No lookup but those of materials, modules and kinds of module drops an `s`. *This takes back the third decision of 2026-12-07 ("Every Spansh list"), a final `s` forgiven in every list of Spansh's.*
- **A refusal shows the valid names.** A name the list lacks is refused, and the refusal gives the caller the names to choose from. For an agent, the refused call is where a person's dropdown would be.
- **No tool that lists names.** A refused guess costs the one call a look-up would cost, a right guess costs none, and agents guess before they look up. A blind test after the cycle shows whether a reader can fail to reach a name through a refusal; that finding would bring the tool back.
- **Names that share a word are offered, and the commodity list is held back** ("put word matching and the held-back commodity list into the plan"). A list of at most 200 names is given whole, after the closest names. A longer list gives the names that fit by a final `s` or share a word with the typed name, when there are between 1 and 25 of them, and not the list; when none does, or more than 25 do, it gives the whole list.
- **No semantic search.** A word is the unit that closes the gap; embeddings would need a remote service or a bundled model, and the caller is a language model already.
- **`FSD` is refused in the searches,** with "Frame Shift Drive" offered first. The description of `find_ships_and_modules` names Spansh's three models of frame shift drive and says that a search for one model never finds another. The one table of abbreviations stays in `gamedata`, and the search uses it to rank. The state tools read `FSD` as before: there the word names the kind and finds every model.
- **The state tools keep their final `s`.** Their tables are the project's own and complete, so a real name matches as typed, and each answer names the rows it shows.

### 2026-12-10 — The answer budget rises to 70,000 characters

- **The owner decided: "Bump it up to 70,000."** `toolkit.ResultBudgetChars` is 70,000 from 2026-12-10. It replaces 45,000.
- **The budget is above Claude Code's line of 50,000 characters,** at which Claude Code moves a tool result into a file unless the tool sets `_meta["anthropic/maxResultSizeChars"]`. No tool sets it, and none will: the owner said that the model still gets the whole answer, in a file, and "That's not a problem at all."
- **Not checked:** where the Claude desktop app draws its own line for a large result; and how many tokens 70,000 characters of an answer are, against Claude Code's default maximum of 25,000 tokens.

### 2026-12-10 — Powerplay, the current system's politics and reputation: what is built

Kept: the rules that stand. (Its privacy rule is under "Privacy".)

- **The weekly cycle** is taken to turn over every Thursday at 07:00 UTC, and the merits of the cycle are the sum of the journal's merit lines since then. It is an estimate, and the tool says so.
- **The merits the next rank takes** follow the rule community sources and several trackers agree on, written in the server's own code; the tool says whose rule it is, and a check on the journals fails when the game gives a rank the rule says is not earned yet. What a rank unlocks is not shown: no source the project may copy from has that table.
- **Reputation with a superpower is shown as the number and as a word; reputation with a faction as the number alone.** The six words and their thresholds are in Frontier's journal manual, for the superpowers. No source says that they hold for a faction.
- **The game's words are passed on unchanged:** a Power, a faction, a state, a government. The server holds no list of them and explains none.
- **A system's control figures are passed on as the game wrote them,** with what community tools take them to mean, said to be their reading. Frontier documents none of them.
- **Not shown, and said so:** the weekly assignments, which the journal does not hold; what a rank unlocks; and what the game does to a pledged player in another Power's system.
- **A rule about the game written in the server's code is not copied material.** The cycle's turn-over, the merits of a rank and the reputation bands are facts that Frontier's notes and manual state, or that several community sources agree on. No file, table or wording is copied.

### 2026-12-11 — The power file: no figure, a file the server cannot use, and another ship's file

The owner's decisions ("Yes, write the plan", and the approval of the plan):

- **A module the file lists with no figure has no figure.** The file is used, the draw is the sum of the figures it gives, and the module has no `power_mw`. No figure is invented. No text says that such a module draws no power, since the server does not know why the game leaves the figure out.
- **A side file that is whole and that the server cannot use has its own state and its own words, and is not read again,** for all the side files, through the one routine. Whole means well-formed JSON. A file that is empty, cannot be read or is not whole is read again as before.
- **A power file the journals show was written while the player's ship was another than the one flown now gives no draw,** and the answer says so and how to get this ship's. The ship stays the player's ship while they are in its SRV. This takes back one part of the tuning cycle's decision of 2026-12-06, by which a file from before a change of ship was stale and still used. What stands of it: a file of the ship flown now is stale after a module line, and after the player left the ship and came back; a file from a time at which the journals do not show the player's ship is stale and used; and a file that is not stale is used only when it lists the ship's power plant.
- **The live checks fail on a whole file the reader refuses.**

## When the game updates

The order of work is in `CLAUDE.md`, "When the game updates". The decisions behind it:

### 2026-12-09 — The Law & Disorder update: what changes now

- **A kind of module the game removed is marked as removed, and its rows stay** ("Mark it as removed", for the Kill Warrant Scanner). The tables keep every row of it, because journal lines inside the look-back still name the module and the server must be able to name it. `gamedata` gains the fact that the game removed this kind of module, and in which update. `engineers` stops listing it among what an engineer works on, and a question or an engineering plan that names it is answered with the removal. A loadout or a list of stored modules the journal recorded still shows one by name.
- **`anarchy` keeps its name** as a security level in `find_systems`. Spansh still names the level "Anarchy"; the tool's text says what the level means now: no police, which the game calls un-policed.

### 2026-12-10 — The journal of the new build: what changes

- **A replay sets aside a module the game removed, and only such a module** (owner: "Yes, strict rule"). A module the server held, of a kind `gamedata` lists as removed, that a list or loadout no longer names is set aside when the build that wrote the list or loadout is the removing update or a later one. It is counted in a figure of its own. A module of any other kind that is held and not listed still fails the check. So a kind the game removes before the server's list has it turns the replay red: that failure is how the removal is noticed, and adding the kind to the one list then corrects the texts, the refusals and the replay together.
- **A state answer warns when the game is newer than the build the server was checked against, for an update and not for a hotfix** (owner: "Updates only"). When the newest journal file read comes from a version that is newer in its first three numbers, every state answer carries one warning that the engineers, blueprints, modules and rule texts may be out of date. A hotfix, which changes the fourth number alone, gives none. The warning ends when the notes have been read, the one constant raised and the owner's copy built again. It does not reach the search tools. The warning's words avoid "out of date", which every state description uses for a part the player can refresh.
- **New modules EDDI has are added to the module table before the second source can confirm them** (owner: "Yes, go with your recommendation"). The names are written as Frontier's update notes write them. The cross-check compares a row the first time FDevIDs has it. No source read says whether an engineer works on such a new kind, so no text of the server may say that none does.

### 2026-12-10 — The weekly check of Spansh's names is turned off

- **The owner decided: "Yes, turn it off."** The cloud scheduled task that watched Spansh's raw values was disabled before its first run; it is not deleted, which only the owner can do, on its page in their Claude account. The server says itself when Spansh no longer lists a value it maps (`*search.SourceValueMissingError`), and the live tests against Spansh fail on a rename.
- What is given up: early notice. Between a rename and the fix, a row no longer shows the renamed service or security level. *Narrowed on 2026-12-12: a search by a covered filter warns when Spansh's list holds a value the server does not map ("The plan set from cycle 38: trade and smuggling", point 5).*

## How work is done: plans, runs, branches

### 2026-12-02 — The owner's role and the development process

- **The owner is very familiar with Go, but will not read the code. They review plans and designs instead.** The owner normally develops on macOS, not Windows; this project is built on the Windows gaming PC.
- **Engineering standards the owner holds plans to:** separation of concerns; low coupling, high cohesion; single source of truth; DRY, but never at the expense of low coupling / high cohesion; thorough testing and validation. Because the owner reviews plans rather than code, plans and designs must be explicit about module boundaries, data ownership and the test strategy.
- **GitHub repo:** the private repo `Nick-Anderssohn/elite-mcp`; the owner makes it public when ready to open source. *Decided on 2026-12-23: "The open-source release", point 1.*
- **How runs reach `main`:** all cycles merge into one feature branch `feat/<run-slug>` (every run so far used `feat/searches`); a standing `feat/<run-slug>-main` → `main` PR is merged by the owner with a **merge commit** (never squash). Agents never merge to main.
- Plan files and the run's state directory must live outside every worktree.

### 2026-12-02 — Interview, round 3: workflow setup and MCP SDK

Kept: the answers that still bind.

| Question | Answer |
|---|---|
| Permissions for unattended runs | **Both a project allowlist and auto mode.** Allow rules go in the project's `.claude/settings.json`. Claude drafts them and the owner approves them before they are saved. Sessions also run in auto mode, which the owner sets. |
| Branch protection on `main` | **None.** Rely on the workflow's rule that agents never merge to `main`; the owner merges the standing PR. |
| Where plan files live | **A git-ignored `plans/` folder in the project folder**, so the owner can open them in the app. Edits the workflow makes to a plan during a run stay uncommitted. After each run, the as-built plans are copied into `docs/plans/` on the feature branch and the previous run's plans are deleted; `docs/plans/README.md` keeps a row for every cycle and the commit to read a deleted plan at (2026-12-13, replacing a copy of every plan kept for good). |
| MCP SDK | **The official `github.com/modelcontextprotocol/go-sdk`, v1.9.0.** |

### 2026-12-04 — The plan is approved; guidance on the per-cycle plans

- **A thorough Validation section matters more than short prose.** "Having a thorough validation section is totally fine. That is more important than keeping the prose short."
- **How much contract a plan fixes.** "The goal should be to define the contracts thoroughly enough that we can ensure the plans are compatible with one another, but not be so prescriptive that they cannot adjust for things they find that we did not account for originally. There is a reconciliation part of the orchestrator workflow that can make some adjustments."
- **After the runs, the plans themselves are reviewed.** The owner wants to evaluate how well the plans worked, find improvements to the planning process, and then build a skill for writing plans like these.
- As applied: each plan says its names and shapes may change when the build finds a reason, with the change recorded in the pull request description. Only real decisions carry the `PROTECTED` marker, because the reconciler will not adjust a later plan across that marker.

### 2026-12-10 — A plan review does no trial build

**The owner ruled that a plan review does no trial build from now on** ("Quit it with the trials during plan reviews from now on. That should be a really rare thing to do.").

## Plan sets: what still stands

### 2026-12-05 — The star search is merged; the search additions are planned

The owner approved plans 09 and 10, the search filters and `system_distance`, on 2026-12-05 ("plans are approved. commit/push the docs."). They are built (cycles 9 and 10); nothing of the section binds new work.

### 2026-12-05 — The additions are built; the station-name fix goes to the tuning cycle

The fix was built in cycle 21: a station name is searched in every spelling Spansh's name lookup returns that matches the name typed. Only names the lookup returned are sent; nothing is generated (owner: "that sounds like a good plan").

### 2026-12-11 — The plan set from cycle 30: scope, privacy and sources

Kept: the points that still bind (point 1, the order of the set, is built; point 6 is replaced, see "How the server answers and words things").

2. **Every plan can reach `main` alone, and none needs a later one.** All are launched once they are ready and reviewed. A run still needs the owner's word.
3. **Privacy.** *Replaced on 2026-12-26: "Anything may go to Spansh, unless it can identify the player".*
4. **Sources.** Spansh stays the only source of the searches; EDSM stays out. A new table is copied only from EDDI, EliteDangerousCore or EDEngineer, as `NOTICE` says. A rule of the game that no source settles is not built: the tool says what is not known.
5. **Research, decisions and probe records are committed to `feat/searches` as the planning goes.** Nothing goes to `main`.

**Not planned, with why:** EDSM as a second source (the owner's decision of milestone 1, and the faults found in its faction data); a ring filter on `find_systems` (a system record holds no rings, and the systems search ignores a ring filter); the signals of other systems, a system's merit modifiers and a table of the activities a Powerplay role allows (no source holds them; Frontier states the activities only inside the game and has changed them in at least eight updates); a threshold of a system's Powerplay state (every number is the community's, and two are disputed); an estimate of the rolls that raise an engineer's rank (no source has a figure; *measured on the journals and decided on 2026-12-25, "The plan set from cycle 45", point 7*); a page token (it changes every paging tool's arguments); notoriety (the journal of the game's build 4.5.0.0 gives it nowhere); an allocation limit for a rare good (no source has one).

**Defaults confirmed by the owner on 2026-12-11** ("Confirm all eight"), kept where they bind new work:

- Another ship is named by its id, the number `stored_ships` shows. `material_trade` is not given another ship.
- The signals tool counts fleet carriers and never names them.
- Synthesis is built on EDEngineer's 65 recipes alone, and where sources differ, EDEngineer's recipe is taken. EliteDangerousCore's fuller file is not copied: its upstream could not be read, and the file's own comment names Inara as its origin.
- **The community's journal schemas** (`jixxed/ed-journal-schemas`). The owner's rule for such a source: "If it matches us perfectly, then we can consider it reliable and keep the changes based off of that data source." So a key's name, place and type are taken from them and nothing else; what such a line wrote is listed and never added up, since no source says what its figures mean; and the tool says what its reading rests on and what rests on older builds. How far they can be relied on is in `CLAUDE.md`, "When the game updates", and `docs/research/journal-schema-comparison.md`.

### 2026-12-12 — The plan set from cycle 38: trade and smuggling

Kept: the points that still bind (point 1, the split, point 3, the black market prices in `trade_log`, and point 6, exobiology after the run, are done).

2. **The server instructions may be up to 4,089 characters** ("Yes, option A"): `maxInstructionsChars` goes from 4,000 to 4,090, just under Claude Code's cut at 4,096, and every check is `n >= maxInstructionsChars`. This replaces point 6 of "The plan set from cycle 30: scope, privacy and sources". *The words "each tool keeping its name and the kind of question it answers" of this point are replaced on 2026-12-13 by point 5 of "The plan set from cycle 42: exobiology": the instructions say what kinds of questions the server answers, by area, and no longer name every tool. The limit of 4,089 characters stays.*
4. **The government Spansh calls Anarchy is `criminal`** in `find_stations`' filter and on its rows, the game's word since 4.5.0.0 ("Yes, criminal"). The texts say that Spansh and the game's symbol still call it Anarchy, and `anarchy` stays the security level of a system with no police. The filter offers every government of Spansh's list, in the game's own words.
5. **A search warns when Spansh's list for a filter it used holds a value the server does not map** ("yes please"), in place of a check at startup or a daily job. Not at startup, since the desktop app starts the server long before any search and only an answer reaches the user; not a daily job, since renames are rare and step 5 of "When the game updates" in `CLAUDE.md` runs the live tests. The filters covered are `find_systems`' security, allegiance and Powerplay state, `find_bodies`' Powerplay state of a body's system, and `find_stations`' government, material trader and technology broker. A rename while the server runs is seen only after a restart.

**Not planned, with why:** request 6, smuggling routes (it waits until these are built, and needs a decision on scope against "Trade route planning" in `docs/features.md`); a black market price modelled on the galactic average (no source ties one to the other); the body an orbital station orbits (Spansh names none); an allegiance filter on `find_stations` (not asked for, and Spansh leaves the allegiance out when it is Independent, so a filter for it would find almost none); where a black market should be by the rule of the 4.5.0.0 notes ("eligible" ports are not defined, and two older rules may still hold).

## 2026-12-13 — The plan set from cycle 42: exobiology

The owner asked for requests 1 to 5 of the sixth round of `docs/feature-requests.md` to be planned, with the text of `current_market` on `mean_price_cr` corrected ("Yes, start planning"), and decided ten points the same day. The research behind the plans is `docs/research/exobiology.md`.

1. **The answer estimates what unsold data is worth** ("let's include that"). A table of each species' base value is copied into `gamedata` from EDDI, a source decision 1 of "The reference tables: seven decisions" already allows, and credited in `data/manifest.json`.
2. **A death clears all unsold exobiology data** ("Yes, clear it"): the analysed species not yet sold and any species not yet finished. Frontier's guide says so for a lost ship and players report it for a death on foot or in an SRV; the texts say it is the server's assumption. A respawn with no death before it clears nothing.
3. **A sale is matched to the oldest unsold analysis of the same species** ("Yes, oldest first"). A sale line names no body, so the match is the server's own when one species was analysed on several bodies, and the texts say so.
4. **`find_bodies` takes the game's genus names and translates them to Spansh's** ("Yes, translate"), so a genus as the exobiology log shows it can be searched for as it is.
5. **The server instructions say what kinds of questions the server answers, by area, and no longer name every tool** ("Yes, rewrite them"). With tool search a model sees every tool's name before it loads any, so the instructions need not list them. This replaces the words "each tool keeping its name and the kind of question it answers" of point 2 of "The plan set from cycle 38: trade and smuggling"; the limit of 4,089 characters stays.
6. **The check by body is an argument of the exobiology log** ("Yes, an argument"), not a tool of its own: a list of body names, and for each whether it was mapped, its genera, the species scanned there and how far, sold or not, and the genera with no analysed species. A body the journals do not name is "no record".
7. **`find_bodies` takes up to three genera, meaning any of them** ("Yes, up to 3"), as Spansh's filter does.
8. **The estimate uses base values only** ("Yes, base only"). What earns the bonus a sale line can record is not settled, so the texts say only that the bonus has been four times the base value.
9. **Three plans in one run** ("Yes, three plans"): the exobiology data in `gamedata`, `journal` and `commander`; the `exobiology_log` tool with the rewrite of the instructions and the text of `mean_price_cr`; and the genus filter of `find_bodies`.
10. **Radicoida Unica keeps EDDI's value of 952,296 credits, marked in doubt** ("Yes, 952,296"). Two sources give 119,037, neither of which the project may copy, but EDDI set its value on purpose in March 2026 and a real sale line of January 2026 paid 952,296. Why the two differ is not known. The other three values the sources dispute are settled by the rule of "The reference tables: seven decisions" and marked in doubt.

**Not planned, with why:** a bonus in the estimate (what earns it is not settled); the least distance between samples of a genus (no one asked for it); Thargoid and space organisms (no source confirms a value; EDDI gives them a placeholder); bodies named from `Scan` lines (`ApproachBody` and `SAASignalsFound` named every body sampled on the build PC); the 75% a fleet carrier is said to pay (the journal writes the full value there, and no source settles it).

## 2026-12-14 — Smuggling routes are not built

The owner dropped request 6 of the fifth round ("never mind on this feature request"): sessions using the server already make good smuggling routes from the tools it has, `find_commodity_markets` for where an illegal good is sold, `find_stations` for black markets updated since the update, `find_systems` for a system's security and `trade_log` for the prices the player was paid. No source gives a black market price to estimate from (`docs/research/trade-and-smuggling.md`, section 3.3). The same day the owner set aside the in-game checks of cycles 42 to 44 and of the credits warning.

## 2026-12-23 — The open-source release

1. **The repository goes public with its full history, unchanged.** No fresh repository, no squash and no rewrite of the history.
2. **A release is two downloads and their checksums, built by a tag.** `elite-mcp.mcpb` is for the Claude desktop app, `elite-mcp-windows-amd64.zip` holds the plain Windows program for every other app, and `SHA256SUMS.txt` holds the checksums. Pushing a tag `v<version>` runs `.github/workflows/release.yml`, which makes a draft release; the owner publishes it. The tag is the one source of the version. A tag with a hyphen is a prerelease; one without must be on `main`. Claude's directory takes no `.mcpb` files, so GitHub releases are where people get it.
3. **The User-Agent says where the project lives:** `elite-mcp/<version> (+https://github.com/Nick-Anderssohn/elite-mcp)`, so that Spansh's operator can find whom to contact. This replaces decision 7 of "Interview, round 4: the high-level plan's decisions".
4. **`elite-mcp setup`, code signing and the MCP Registry are built only if users ask for them.** The downloads are easy enough to install without them. *Changed on 2026-12-25: they are tied to no version.*
5. **The Claude plugin is left out.** The Claude desktop app already shares its local servers with its Code tab, and Anthropic's directory blocks a plugin that fetches a bundle, and holds one with a compiled program for review.
6. **The owner uses the release's bundle, like every user,** in place of a copy built from `main`. So the development build is named `elite-mcp-dev.exe`, and a running `elite-mcp.exe` is the owner's. The Claude desktop app runs only one of two servers that share a name: with a hand-made entry `elite-mcp` beside the installed bundle, it ran the entry's program and not the bundle's (seen 2026-12-23).
7. **Spansh is content with a public tool using its API,** by the owner's word on 2026-12-23. The release does not wait for an answer on the EDCD Discord.

## 2026-12-25 — The plan set from cycle 45: station filters, carrier access, rank rises, statistics and faction reputation

The owner asked for four things found missing in use, decided the points below one by one, and approved the design of four plans ("Yes, that looks good."). Later the same day they widened point 2, which added a fifth plan, and confirmed points 15 to 19 for it one by one. A quote marks the owner's own words on a point; the points without one were approved with the design.

**The searches**

1. **The three station searches share one set of named filters** ("Yes, plan it that way"). `find_stations`, `find_commodity_markets` and `find_ships_and_modules` take the same station filters, from one definition, with the same names, refusals and meaning. `station_market`, which looks up one named station, takes none of them. There is no free-form filter of field, operator and value: Spansh ignores a filter it does not support without an error, so a wrong one would give wrong rows, while a named argument gives the caller its valid values and is refused when wrong.
2. **A field of a row that Spansh can filter on has an argument that does** ("I'd rather just be able to filter however Spansh can."). The rule covers the six `find_` tools, and a test enforces it. A field without one has a reason in `docs/features.md`: that Spansh cannot filter on it, which rests on a live search, never on the absence of an error, or that it is the server's own count. The first form of this point, approved with the four plans, took any reason, such as that nothing asked for a filter; those fields say "Not built yet" until the fifth plan is built. The arguments are named ones, as point 1 says.
3. **`find_systems` filters on `government` and `primary_economy`** (part of the same answer). A system's government has a list of its own, 13 words, since Spansh's list for systems lacks three that its list for stations has. The words are those of `find_stations`, so an anarchy is asked for as `criminal` in both, and `anarchy` stays a security level. A row keeps showing Spansh's own word.
4. **Every fleet carrier is listed with who may dock at it, and filtering on it is optional** (the owner's proposal). Only the player knows whether a friends' or a squadron's carrier lets them in. The words are `all`, `friends`, `squadron`, `squadron_friends`, `none` and `unknown`, in a row and in the filter `carrier_docking_access` alike. `unknown` is never read as open. Each row gives the date of Spansh's record. The filter narrows the carriers alone; the server leaves rows out itself and counts them.
5. **No docking refusal from the journal is shown on a row** ("Leave them out"). A refusal does not say which access the carrier has.
6. **`carrier_docking_access` without `include_fleet_carriers` is refused** before any request to Spansh ("Refuse it").

**Engineers**

7. **An engineering plan keeps one total, and it counts the player's rank with an engineer rising along the way** ("Yes, one total"), by the rule that the third roll of the grade equal to the rank raises it. Rolls with one engineer count together over the plan's entries, in the order the call gives them. The total is marked an estimate when a rise, or a rank that is not known, affects it, and stays an exact count otherwise. This changes "It is an exact count" of "The test with the game running", and the line on an estimate of such rolls among what "The plan set from cycle 30" did not plan.
8. **With no rank to start from, the count starts at rank 1:** an engineer not unlocked, an engineer whose progress is not known, and an entry with no engineer to name. With progress not known, a plan with a grade still to do is always an estimate.
9. **Rolls the plan's own entries cannot give are named and kept out of the total** ("Go with your recommendation."): up to three of the grade equal to the rank, with that engineer, on another module. When another entry with the same engineer gives them, the plan says to do that entry first, and nothing is missing. That a roll at a remote workshop, from a pinned blueprint, raises no rank is given as the players' reading.
10. **`engineers` says what raises the player's rank with an engineer** ("Yes, add it"): kinds of activity and no amounts, in the project's own words, from EliteDangerousCore alone, so the text calls it the community's reading. For the 13 engineers on foot it says that it is not known.
11. **The rank rule is checked on the real journals,** over the rolls made at the engineer's own base; the others are counted apart.

**The player's record**

12. **`career_statistics` is a tool of its own** ("Yes, its own tool"): the game's lifetime statistics as of the last login, every section or those named, under the game's own names. The server keeps no list of the sections or figures.
13. **`faction_reputation` is a tool of its own** ("Yes, its own tool"): the last figure the journals of the last 180 days give for each faction named, with the system and the time; with no name, a paged list of every faction whose figure is not 0, highest first, and the count of those at 0. A faction the journals do not hold is reported as not seen, never as 0. The figure has no word beside it, as decided on 2026-12-10.
14. **A plan's cost in Merc Coin is not compared with what the player has.** The statistics hold a figure named `MercCoins_Current`; Frontier does not document it and nothing on this PC confirms that it is the balance. `engineering_plan` names the figure and says so.

**The filters of the fifth plan**

15. **The market search has one price limit for each side:** `max_price_cr` only when buying, `min_price_cr` only when selling. The wrong one is refused with an error that names the right one.
16. **With `rare_goods`, `commodity`, `min_quantity` and `max_price_cr` narrow the search** and all describe one good. `min_quantity` has no default there.
17. **One `max_ship_price_cr` holds for all ships of a call;** each module has its own `max_price_cr`.
18. **The stations' `allegiance` offers `independent`,** sent to Spansh as a missing allegiance. Its text says that construction sites, engineers' bases and prison ships have none either and can be among the rows. Beside another allegiance it is refused, with an error that says to search twice.
19. **Every faction condition of `find_systems` describes one and the same faction, with no exception.** So `faction_states` with `factions_present` now asks for the named faction in that state, where any faction in the state was enough before. With several names, all must still be present, and at least one of them must meet all the other conditions. `controlling_faction` alone names the faction that must meet them; with `factions_present`, one of the present factions must meet them and the controlling one only has to control.

**Room.** `engineering_plan` and `find_systems` cut words before they add any; each station search keeps 200 bytes of its description free for carrier access; the largest `find_systems` answer grows by at most 1,500 characters; the server instructions grow by at most 200 and stay under 3,200. The filters of point 2 put their words in the arguments' own texts; `find_systems`' description may end a few bytes longer with them, under 4,000.

**What was measured on 2026-12-25,** as counts, and may rest a text:

- *Spansh, carriers.* The values are `All`, `Friends`, `None`, `Squadron` and `Squadron Friends`, and a record with no value lacks the key: about half of 2,994 carriers near Sol. A filter on several values gives those values alone; no filter keeps the records with no value, and `<>` is ignored. So Spansh can neither exclude an access nor keep the unknown ones.
- *Spansh, the fields of a row.* It honours a filter on each of these: a price, in the same entry as a commodity's name and quantity, for a ship, for a module and for a station's own rare good; that good's name and supply; a station's allegiance, name and body; a body's or star's name and type; a star's spectral and luminosity class; the time of a record; one faction's name, state, influence, government and allegiance, together in one entry; the three control figures of a controlled system, of which the control progress was below 0 in 8 systems and above 1 in 22; and the name, arrival distance and large pads of the one station that offers a service. It ignores a filter on the ship an armour is for, a weapon's mount, a ring's name, a faction's active states and the progress of a Powerplay conflict.
- *Spansh, names.* A body's `name` given as one string finds every body that shares a word of it (37 for `shinrarta dezhra a 1`), and as a list exactly the names listed, capitals included. A lookup of body names, `/api/bodies/field_values/name?q=`, gives the right spelling and the id, and stations are found by their body's id.
- *Spansh, allegiance.* The stations' list has 7 values; only 2 stations in the whole galaxy have `Independent`, since Spansh leaves the allegiance out for nearly every station of an independent faction. A search for a missing allegiance, `{"value": null}`, finds them: 166 of 418 stations within 20 ly of Sol, the other 252 having one of the 7 values. Of 218 rows it gave around three other systems none had an allegiance, 193 belong to an independent faction, and the other 25 do not or could not be matched: 17 construction depots, 7 stations of government Engineer, 1 of government Prison. No fleet carrier seen has an allegiance (345 near Sol). `null` in a list with another value is an error (HTTP 500).
- *Spansh, one faction.* Two conditions in two entries can be met by two factions, in one entry only by one: within 20 ly of Sol, one faction's name and a state gave 3 systems in one entry, and 18 hold that faction and any faction in the state. Two names and a state in one entry, beside an entry for each name, gave exactly the 4 systems where both are present and one of the two is in the state. An influence is honoured as `{"comparison": "<=>", "value": [low, high]}`, an upper end alone too, and gives nothing as `min` and `max`.
- *Spansh, systems.* The list of governments has 13 values; the stations' list also has `Engineer`, `Megaconstruction` and `Private Ownership`. The list of primary economies has 11 values, one of them `None`, which rows show and a filter finds.
- *Rank rises.* 41 in the journals: 37 on the third roll of the grade equal to the rank, 2 on the second, 2 with no roll, and never more than three such rolls without a rise. So the count can be too high and has not been seen too low. All 11 engineers unlocked in the journals started at rank 1. Of 489 rolls, 69 were made away from the engineer's base, none of a grade equal to a rank below 5, so the journals do not show whether such a roll counts. `RankProgress` does not move in thirds and does not give the rolls left. By the rule, two modules from rank 1 to grade 5 take 40 rolls; one to grade 3 and then one to grade 5 take 34, and the other order 31.
- *Statistics.* One line at each login, 15 sections, every value a number and none nested, with four different sets of keys seen. `Crime.Notoriety` is only in lines of builds before 4.5.0.0. The meaning of `MercCoins_Current` rests on its name alone.
- *Faction reputation.* The figure belongs to the faction, not to the faction in one system: of 222 next sightings in another system, 182 gave the same figure, and 39 of the other 40 had a line between them that can change it. No two factions' names were equal but for case.

Points 2 and 18 change what "The plan set from cycle 38" did not plan, a filter on a station's allegiance.

**Not planned, with why:** a filter on a field Spansh ignores one on (the server would have to leave rows out itself, and pages would come up short); the rolls of a grade that is already full (whether the game allows them is not known); a word for a faction's reputation (no source gives thresholds for a faction); a tool for stock module figures, where a material was collected, and a carrier looked up in the current system (set aside; the signals tool never names carriers); power-only loadout simulation (a later decision of its own). *Neutron star routes stood here too: decided on 2026-12-26, below.*

## 2026-12-26 — The route plotter, `plan_route`

The owner asked for long routes with neutron star boosts, decided the points below one by one, and approved the whole tool ("Yes, go ahead and write the plan."). A quote marks the owner's own words on a point; the points without one were approved with the tool. This replaces the rule of 2026-12-05 that kept Spansh's route plotters out.

**The tool**

1. **One route plotter, and each request says whether to use neutron stars** ("Yes, the tool should be one route plotter where each request says whether to use neutron stars."). The tool itself refuses a new route that does not say, and never picks a default ("Yes, enforce it"): flying into a neutron star's jet is the player's choice.
2. **Spansh's exact plotter, and no local copy of the systems** ("Use the exact plotter").
3. **It offers what the plotter supports, as named arguments,** and not only the uses the request named. Left out are the settings Spansh ignores, below, so a trip with stops is one call for each leg.
4. **A slow plot answers "still being plotted" with an id** ("Yes, with an id"), and a later call collects the route by it.
5. **Plots go to Spansh one at a time** ("Let's keep it one at a time. I want to be courteous, of course."). The tool starts no second plot while one of its own is running.
6. **The live checks of a run may make up to three plots a round,** one at a time ("Yes, that is fine.").

**The ship**

7. **Every ship figure is an optional argument that defaults to the ship's own** ("Yes, with those rules"), by four rules: values that set the same thing, a jump range and an optimal mass, are refused together; a drive can be named, its fixed figures then come from the server's table, and a drive the ship does not have also needs a jump range or an optimal mass; the answer lists every figure used, where each came from and the jump range that results; and with every needed figure typed no ship of the journals is needed, where otherwise the refusal names the missing ones.
8. **A typed jump range changes only how far the ship jumps** ("Yes, only the range"). It is the game's MAX figure, with no cargo and fuel for one jump; mass, tank and fuel per jump stay the ship's.
9. **Cargo is what the ship being flown carries now, and a typed number wins** ("current cargo, but we should provide a way for the LLM to override that."). Another ship, or a hold not written yet, counts as empty.
10. **Module figures may be bundled** ("we can completely get rid of that rule."). The rule of 2026-12-05 that bundled none but stock power is gone.

**What was measured on 2026-12-26,** and may rest a text:

- *The plotter.* `POST https://spansh.co.uk/api/generic/route`, a form, answers 202 with a job id; `GET /api/results/<id>` answers 202 while it runs and 200 when it has ended. 24 requests for a route. In the default style a plot takes 31 to 53 s whatever the distance, in another style 8 to 82 s, and one that finds no route up to 272 s. A plot without a route is HTTP 200 with `incomplete` and a `reason`, and can hold a long partial route. The same request gives the same job. A job of another client more than two months old was plotted again when asked for.
- *Its settings.* It honours a route without neutron stars, FSD injections always and their strength, a ship already supercharged, secondary stars left out, a refuel at every scoopable star, a least fuel to keep, and the six route styles. "Injections when required" is echoed and changed nothing in two tests. It ignores `via` and `max_time`. No field gives the fuel in the tank: every route starts with a full one.
- *The ship.* The jump mass is the unladen mass, the cargo and the main tank's fuel; the reserve tank does not count. The fuel of every jump of every route, recomputed from the figures sent, was within 0.0001 t.
- *The game's range.* Worked out again from the drive's figures, `MaxJumpRange` agreed within 0.0001% on all 241 `Loadout` lines of the journals. The game writes no `Loadout` after an engineering roll: none of 57 rolls on a drive was followed by one at once, and in 7 cases jumps were flown first.
- *The drive figures* are EDDI's. Its class 8 SCO rows are wrong: public `Loadout` lines give an 8E drive 13.6 t of fuel for a jump and an optimal mass of 2,800, and an 8A one 4,670, as coriolis-data and EDSY do. For the ordinary class 8 drives no second source gives any figure but the power and the multiplier.
- *The game's rules.* Frontier's journal manual says that a neutron star's or white dwarf's jet can damage a ship's modules (`JetConeDamage`). Frontier's update notes of 2025-12-02 speak of supercharging "when using a fuel scoop", which ties the two and does not say that a scoop is required.

**Not planned, with why:** stops on the way, calculation time and the fuel in the tank at the start (above); a laden range in `ship_loadout`; reading a pasted EDSY or Coriolis build, since every figure can be typed.

## 2026-12-27 — Sort orders in the searches

The owner asked for every sort order that Spansh supports, in all six searches ("Maybe we should just support all the sort orders that Spansh supports. Same philosophy is why we go with the generalized filters"), and approved the design of three plans ("Looks good. Let's write the plans."). A quote marks the owner's own words on a point; the points without one were approved with the design.

1. **Each search sorts by every field Spansh was shown to sort by,** in either direction, from a closed list of its own. A field of Spansh's own list of sortable fields that a search does not offer has a reason in `docs/features.md`, and a test holds both.
2. **Each row shows the value it was sorted by,** in one property, for every order but distance and price: a number, a time, or Spansh's own word.
3. **A value shown only because a search sorted by it needs no filter** ("Yes, option A"). This is an exception to the rule that a field of a row that Spansh can filter on has an argument that does (2026-12-25, point 2). The seven visit figures of a station are the only fields it covers that get a filter all the same.
4. **The seven visit figures share one list argument** of limits, and do not take fourteen.
5. **A direction is required for every order but distance and price,** which keep today's: a guessed one would answer "the hottest" with the coldest. A search that gives no sort argument sends Spansh the request it sent before.
6. **A commodity's price and quantity are orders of `find_commodity_markets` alone,** the one search of the six that takes a commodity.
7. **A station row shows the visit figures the search filtered on** ("we should definitely show the figures"). The rule behind it, for every tool, stands in `CLAUDE.md`, "Project rules", in the owner's sense: data with "a strong tie to the request being made by the LLM" is "critical information", and "I'm not saying we should spam the LLM with too much data".

**What was measured on 2026-12-27,** and may rest a text:

- *What sorts.* `GET /api/<systems|stations|bodies>/sortable_fields` lists 38, 55 and 55 fields. Each was asked for in both directions, 366 requests, and 19 more settled what the plans had left open. A field counts as shown only when the rows stood in order both ways: 25 fields of systems, 44 of stations and 50 of bodies, beside distance and the two market prices.
- *What does not.* Spansh ignores a sort by a list, such as a station's modules, ships and services or a system's stations and factions. `body_name` of stations answers HTTP 500. The Thargoid war fields and a system's `state` held no useful value anywhere.
- *A field Spansh does not know* gives HTTP 200 and no error: the key is skipped, and the rows follow the next key, or none.
- *Rows with no value* stand last in both directions, in all three kinds of search.
- *Words* are in the order of their bytes, capitals before small letters.
- *A list*, such as a system's Powers or a body's rings or belts, goes by its lowest entry ascending and by its highest descending.
- *Rows of one value* stand nearest first when `distance` is the second key, after a number, a word, a list and an order with a name alike. Bodies or stations of one system are equally far, so nothing parts those.
- *A share* of a material, a gas or a solid is sorted rounded to four decimals, while a row shows up to six: two that differ by less than 0.0001 can stand either way. Gravity, temperature and arrival distance are sorted as finely as they are shown.
- *Shares of a station's economies* are no percentages: Spansh's own list gives them up to 999.
- *Some records hold impossible values:* a station dated 2198, and shares of ice, metal or rock above 100.
- *Visits.* Spansh does not document what it counts as a visit, how `trending_24h` is worked out, or how far behind the figures are. Only stations with 20 or more visits in 24 hours had a `trending_24h`, 71 of 1,577. Spansh's system search was seen to be refreshed about once an hour, over one interval; its station search was not watched.

**Not planned, with why:** a filter on the other fields no row shows (point 3); live activity from the game's event feed, of which the visit figures answer the most asked part.

## 2026-12-27 — What the answers left out

A review of all 33 tools against the rule in `CLAUDE.md`, "An answer shows what the request was matched on", found nine gaps. The owner chose to close them all ("Yes, close all 9 that way with plan 55 added to the run"):

1. **`find_commodity_markets` and `find_ships_and_modules`** show on a row its government, allegiance, material trader, technology broker and the time its record was updated, each only when the call filtered on it. This replaces the limit of 2026-12-25 that the shared station filters add no field to a row.
2. **The same two** say once the greatest age of the data that the server took, when the call gave none.
3. **`find_bodies`** shows the hotspots of the rings that a search by ring type alone found, at most four kinds a ring with a count of the rest.
4. **`engineering_plan`, `material_trade` and `ship_cargo`** say which ship the answer is of, by its type and id. The ship's name and ident are given only when the call names a ship, as before.
5. **`exobiology_log`** says when a death removed unsold data from the log, and what was lost.
6. **`stored_modules` and `materials`** count what a filter left out because the value it needs is not known, in one count for each tool that covers all its filters. The review named the rating and the cap; the owner widened it.
7. **`plotted_route`** names the system the jumps left are counted from.
8. **`material_trade` with a plan** counts the materials that could pay but for the plan.
9. **`engineers`** names the kind of module that `offers` was read as.

What a request fixes is not repeated on a row: the services, the one faction, the one body or the one prohibited good it asked for.

## Open items

- Whether to ask Frontier's community team for its position on redistributing game data ("The reference tables: seven decisions"). Not decided.
- What the game's legal state words mean (2026-12-06). Three kinds of reading exist, from one PC: `Allied` in two systems the player's own power controls, `Hostile` in one system another power controls, and `Speeding` for a few seconds on leaving a station. Until a source settles it, no text says what `Allied` or `Hostile` means beyond what was seen, and no text gives any other word a meaning.

Current state and ordered next steps are in `docs/status.md`.
