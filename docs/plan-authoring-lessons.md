# Lessons on writing plans for the pr-cycle workflows

Written on 2026-12-09 for the owner, who will build a plan-writing skill from it on another computer. It collects what 25 plans and 8 runs of `pr-cycle-orchestrator` on this project taught about plans that work in that workflow.

How to read it:

- **Section 2 is the owner's guidance,** in the owner's words where they were recorded. Everything else is Claude's own reading of what happened, not a rule the owner set.
- **Each lesson names what taught it,** so it can be weighed or dropped. "Cycle 13" means plan 13 of this project; the plans are in `docs/plans/`.
- **Section 3 describes the workflow as installed on the gaming PC** (the `windows-and-skip-ci` branch of `agentic-dev`), read from its scripts and prompts between 2026-12-04 and 2026-12-08. Check those facts against the version on the other computer before a skill repeats them.
- **Some traps are specific to Go, Git Bash and Windows.** They are marked, because the class of trap carries over and the command does not.
- Section 13 is what Claude would put in the skill. Section 14 is what the evidence does not settle.

## 1. The evidence

| Run | Plans | Result | Drifts the reconciler found | Stops for a person | Review rounds per cycle | Agents | Time |
|---|---|---|---|---|---|---|---|
| `searches` | 01 to 07 | 7 of 7 merged | 14: 13 settled in code, 1 by amending a plan | none | 1 to 3 | 154 | about 6.6 hours |
| `stars` | 08 | merged, in two legs | none | none; the first leg was cut off during implementation | 2 | 22 in the second leg | not recorded |
| `additions` | 09, 10 | 2 of 2 merged | 1, settled by amending a plan | none | 2 and 1 | 44 | about 1 hour 50 minutes |
| `player-state` | 11 to 20 | 10 of 10 merged, in three legs | 8: 2 settled in code, 6 by amending a plan | 1: cycle 13 stopped at the review round limit | 2 to 4 | 249 | about 15 hours |
| `tuning` | 21, 22 | 2 of 2 merged, in four legs | 3 findings on plan 22, over two stops | 2: plan 22 stopped twice at the reconcile gate, before any code | 1 and 1 | 22 in the first leg | not recorded |
| `live-use-2` | 23 | merged | none | none | 2 | 27 | about 1 hour |
| `blind-test` | 24 | merged | none | none | 2 | 26 | about 1 hour |
| `refused-names` | 25 | merged | none | none | 3 | 27 | about 64 minutes |

Every run had CI skipped (`skipCi: true`) and merged each cycle automatically into one feature branch, so each plan's `## Validation` section was the only gate.

What the figures show:

- **All 25 plans merged, and none was abandoned or rewritten from scratch.**
- **A cycle costs about 22 to 27 agents and an hour to an hour and a half.** That is the price of every plan, however small, so small changes are grouped into one plan.
- **Validation passed in the first round wherever it was recorded:** 14 cycles (01 to 10, 21, 23, 24, 25). There is no figure in the sources read here for the other 11.
- **Every one of the three stops for a person involved one class of plan defect:** a rule about data at the edge of what the program had read. Cycle 13's rule compared a file's time with lines that might not have been read; plan 22 promised an answer that did not depend on earlier calls, when it did. Section 9 has the check.
- **Drift fell as plans were written against existing code and reviewed with experiments:** 14 drifts for seven plans written before any code, 8 for ten plans written before their code but reviewed by agents who ran commands, and 0 or 1 for plans written against merged code. The exception is plan 22, whose three findings were one promise the merged code did not keep. The runs differ in size and kind, so this is a direction, not a measurement.
- **No drift does not mean the plan was right.** Plan 24 ran with no drift and no stop, and built a rule the owner then judged wrong; plan 25 took it back. Section 8 has what would have caught it.

## 2. The owner's guidance

These are the owner's points. Quotes are their words.

- **Validation before brevity.** "Having a thorough validation section is totally fine. That is more important than keeping the prose short." The reason given: the run is unattended with CI skipped, and there is no frontend to judge by eye, so each plan's Validation and tests are the only gate.
- **How much contract a plan fixes.** "The goal should be to define the contracts thoroughly enough that we can ensure the plans are compatible with one another, but not be so prescriptive that they cannot adjust for things they find that we did not account for originally. There is a reconciliation part of the orchestrator workflow that can make some adjustments."
- **What the owner reviews.** Plans and designs, not code. They judge them on separation of concerns, low coupling and high cohesion, single source of truth, DRY (never at the expense of coupling or cohesion), and thorough testing and validation. So a plan must spell out module boundaries, which module owns which data, and the test strategy.
- **One unattended run, with the owner's check at the end.** Chosen for milestone 1 on condition that Validation and the tests are very thorough, and chosen again for milestone 2 (ten cycles) against Claude's recommendation of two runs. Claude's reading: this is the standing preference, so plan for one run and put the effort into Validation and into what crosses a cycle boundary.
- **Open decisions go to the owner one at a time, each with a recommendation.**
- **The finished plan set is reviewed by a strong agent at high effort before the run.** The owner asked for it for the first set ("Fable agents at xhigh"), and again for plan 08, for plans 09 and 10 ("when you are done drafting the plans, have an opus agent on xhigh effort review the plans") and for plan 21. Claude has treated it as standing since.
- **A wrong tool description is a defect, not a nit.** "We can't have incorrect tool descriptions. That is more severe than a nit in my opinion." And each review finding is checked for accuracy before it is fixed, "rather than a hallucination or mistake by the reviewer agents".
- **After a second stop by the workflow's plan checker, get an independent review before relaunching.** "If the plan checker that's part of the workflow finds another issue, you might want to have a different subagent (opus on xhigh effort) check the plan before kicking off the workflow again. It seems like the workflow agent is prone to finding just one issue and surfacing that rather than surfacing all the issues it finds."
- **Research, decisions and plans are written into the repository's `docs/`,** and read before anything is researched again.
- **Tough calls go to the owner first, with a recommendation.**

## 3. How the workflow reads a plan

These facts shaped the plans more than any style rule did. The first lesson is the general one: **read the workflow's scripts and prompts, not only the skill text, before writing plans for it.** Several facts below were not in the README.

**Who reads what**

- The decomposer and the reconciler read only the plan.
- The implementers, the validation fixers, review triage and the fix agent read the plan with the code.
- The lens reviewers never see the plan. They see the diff.
- The live validator runs only the steps of `## Validation`.

**What follows from that**

- **The whole `## Validation` section is copied as steps.** A note placed in it becomes a step. Notes for the validator go in their own section just above.
- **A deliberate choice that a reviewer may flag must be in the plan.** The fix agent rejects a finding only when fixing it would violate the plan. A choice the plan does not state gets "fixed".
- **The plan is not read from its folder.** The orchestrator copies it into the worktree under a fixed name and hands the cycle that path. The plans folder is in no worktree. So "in the same folder as this plan" points nowhere. Claude wrote exactly that, and found the mistake only at launch.
- **What a plan cites must be committed on the base branch before launch.** Implementers work in a fresh worktree. Probes and decisions that sat uncommitted in the project checkout would not have been seen (plans 09 and 10).
- **A plan may depend only on what merged code holds, never on a name another plan only planned.**

**The reconciler**

- In a run of several plans it reads each next plan against the merged code before that plan's cycle starts.
- It settles a drift in one of two ways: the plan stands and the coming cycle makes the code conform, or the code is right and the plan's text is amended.
- A `<!-- PROTECTED -->` marker beside a contract forbids amending the plan to fit the code.
- In these runs it stopped for a person only when a finding was ambiguous and touched a `PROTECTED` rule.
- It tends to surface one finding per stop (the owner's observation, section 2). A stop cost about eleven minutes and one decision from the owner each time.

**Validation in a cycle**

- A step whose outside prerequisite is down is "could not run", and it stops the cycle with no fix attempt. So each step says whether it needs the network, and a live step says that an unreachable service means "could not run", not "failed".
- With `skipCi`, nothing but the plan's steps runs lint, type checks, formatting or a cross-platform build.

**Limits and relaunches**

- The review round limit defaults to 3. A cycle that reaches it stops with its PR open.
- The orchestrator never re-enters a cycle whose PR is open: a relaunch stops in under a minute. The fix is made on the cycle branch by hand, the sub-PR is merged into the feature branch, the plan is amended to say what was built, and then the run is relaunched.
- A run cannot be resumed from its journal after the session restarts or is rewound. It is launched again with the same arguments; the worktree and its commits are reused.
- The harness relays the user's latest message to every agent as a request that wins over the agent's task. The `launchMessageNote` argument exists to say what that message is. It is written fresh for every launch.

**The agents' shell** (specific to this harness)

- A command has a default limit of two minutes, and a workflow agent whose command is moved to the background never gets the result. Any step that can run longer says "foreground, timeout 600000 ms" in the project's `CLAUDE.md`, in the plan and in the run's `testNotes`. Each step stays under ten minutes.

## 4. The order of work that held up

1. **Research by subagents, written into `docs/research/`,** each report spot-checked by Claude and the spot-check written beside it.
2. **Live probes of anything outside the project that the design depends on,** recorded in a probes file the plans can cite.
3. **A high-level plan.** It holds the architecture and who owns what, the test levels, the list every cycle's Validation follows, a table of cycles with "done when" and "promote", a table of what crosses each cycle boundary, and a plain list of what the tests do not cover.
4. **A review of the high-level plan against the code, before the owner reads it.** For milestone 2 one reviewer found 4 blockers and 22 smaller points, and all four blockers were things only the code showed.
5. **The owner's decisions, one at a time, each with a recommendation,** recorded with the date in `docs/decisions.md`.
6. **The owner's real questions as named test scenarios.** Each question became a tool call plus a check that any correct answer passes. Every tool cycle then had an acceptance test that did not need the owner present.
7. **The per-cycle plans,** in dependency order.
8. **A review of the plan set** (section 10), fixes, and a second look at the fixes.
9. **Pre-launch checks** (section 11), then the launch.
10. **After the run,** Claude's own check of the merged branch, then the plans copied into `docs/plans/` (section 12).

Two working habits made step 7 cheaper:

- **Save design notes for the plans still to write in a scratch file before a context compaction.** Ten plans do not fit one context window. The owner keeps the window under 60% and asked to be told when a compaction was due.
- **Do not edit plans while a reviewer is reading them.** Whatever is edited after a reviewer finished reading is unreviewed.

## 5. The shape of a plan

Every plan from cycle 01 to 25 used the same sections, in this order. Two were added on the way: "Builds on" from cycle 03, and "What was measured" from cycle 21 on. Plans ran from 199 to 507 lines.

```markdown
# Cycle N: <what it adds>

**Promote:** yes/no — <why this merge is, or is not, shippable on its own>

## Goal
## Read first
## Builds on
## What was measured
## What changes
## Contracts
## Rules and traps
## Out of scope
## Acceptance criteria
## Before running the validation
## Validation
```

What each section is for, and what made it work:

| Section | What goes in it | What made it work |
|---|---|---|
| Promote | One line, copied into the launch arguments. | Decided when the plans were cut. Cycles 02 and 11, which added no tool a client could reach, were "no". |
| Goal | What will be true after the cycle, as a short numbered list, with the decision it comes from. | It names the decision's entry in `docs/decisions.md` instead of retelling it. |
| Read first | The project's `CLAUDE.md`, the decisions and research that apply, and the code the cycle changes or builds on, by file and function. | It also says which of those files do not change. |
| Builds on | The merged commit the plan was written against, and the things earlier cycles made that this one uses. | The sentence "Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right." |
| What was measured | The probes behind the plan's figures: the date, what was read, what was not read, the numbers, and the result of a reviewer's trial build. | Every limit and budget in the plan points back to a number here. |
| What changes | A table of paths and what happens in each, then one paragraph that names what does not change. | It lists the docs too. A doc left out here was the only drift of one run. |
| Contracts | The rules, numbered. The names that are fixed, and a sentence that every other name is the implementer's choice. | Section 6. |
| Rules and traps | Standing rules, budgets with today's figures, old tests that will fail on purpose, tests that must pass unchanged, which golden files change and no other. | The implementer reads this before the first full test run. Reviewers' trial builds confirmed the lists were complete. |
| Out of scope | What a reader might expect and will not get, each with its reason or the decision that set it aside. | It stops an implementer or a fix agent from adding it. |
| Acceptance criteria | A table: number, criterion, the tests by name with their subtests, or the Validation step. A suggested split into parts, marked as a hint. | Every criterion maps to a named test or a step. Nothing else checks the criteria. |
| Before running the validation | Notes for the validator: which steps use the network or private data, foreground and timeout, what a step may print, what "could not run" means. | It keeps the Validation section to steps alone. |
| Validation | Numbered steps and nothing else, each a command and the outcome to observe. | Section 7. |

## 6. Contracts and the PROTECTED marker

**The altitude**

- Pin what a later plan, or another part of the same cycle, depends on: the names and shapes that cross a boundary, and the invariants. Plan 25 fixed six names "because two parts of the cycle meet at them" and left every other name to the implementer.
- Say in the plan that an implementer may change a contract when the code or a dependency demands it, and must record what changed and why in the pull request, so the reconciler and later cycles see it.
- When every plan is written before any code exists, put a table in the high-level plan of what crosses each cycle boundary. A draft without one had a question one cycle before the data it needed, a package used one cycle before it was created, and a false claim that later cycles were independent.

**The marker**

- Mark only a real decision, never a whole contract section. The reconciler will not adjust a plan across the marker, so every needless marker is a possible stop.
- Put it on a sentence that states only the decision. A sentence that also names a function or a field of an earlier cycle turns a harmless rename into a stop for a person.
- Before marking a promise, ask what merged behaviour already breaks it. Both stops of plan 22 were behaviour of merged code that a new protected promise did not cover.
- Say who decided it and when: "The decision (owner, 2026-12-08): ...".
- When a plan takes back a protected rule of an earlier cycle, say so in those words, and say which rule stands again.

**Checks on each contract** (each one was a real defect in a draft or a drift in a run)

- **Types.** A type written in a plan follows the project's rule for that kind of value. Two ids typed as signed where the project's ids are unsigned cost three plan amendments. Grep the merged code for how the same kind of value is typed.
- **Names.** A name a plan gives a new thing is checked against the names already in that package. A planned constant collided with an existing type.
- **"Comes from package X".** Check twice: X exports it, and the consumer may import X. This went wrong in two different runs.
- **"New" kinds.** Before listing a warning or error kind as new, grep for one that already says it.
- **Both sides of a comparison.** For every check that compares a query value with a result value, write down the type on each side. Where one is the domain's enum and the other is the outside API's string, the plan forces the implementer to copy a mapping or guess.
- **Where a rule lives.** For every validation rule, name the module that owns it. A rule for one tool assigned to a type shared by three tools cannot be built as written.
- **Where an output value comes from.** For every output field, name the domain field it comes from. Three drifts of the first run were an output field with no slot to carry its value across a boundary.
- **Where a readable name comes from.** For every name a tool shows or takes, ask what turns the source's code into words. One gap needed a new owner decision late.
- **Shared things.** Where a plan says "shared", say what the second user needs from it. A shared helper shaped by its first user caused two drifts.
- **Freezes.** A field an earlier cycle "will not change" is a freeze a later plan may need to break. Ask of each freeze which later plan reads that field differently.
- **Arithmetic.** For any arithmetic a plan pins, try the edges in a REPL. A ceiling of a quotient was off by one from floating point, and an input near zero overflowed an integer.
- **Several matches.** When a plan resolves what the user typed, through a loose lookup, to one exact value, say what happens when the lookup returns several values that are equal under the matching rule.
- **The edge of what was read.** A rule about "after time T", or about data older than a snapshot, needs a line for "T is before anything we read". An answer promised to be the same whatever was asked before needs a list of every input older than the point the answer starts from. This class caused all three stops for a person.

**Texts the model reads** (tool descriptions, schema texts, error texts, server instructions)

- For every sentence a plan tells a description to make, ask whether it is true in every case the tool covers. One planned sentence was false two lines below a sentence that named the exception.
- When a description counts things, count them in the source's own list. A plan said "the two drives" where the source listed three.
- "X is in every answer" needs the not-known case.
- For every existing description, ask from which cycle on it becomes false. A new capability can make an old sentence wrong long before the cycle that was meant to reword it.
- Give each statement of a description a test or a live check, and hold wording that several texts share to one constant, or to one test where the text cannot be a constant.

## 7. The Validation section

**Form**

- Numbered steps and nothing else, before or after. Each step is a command and the outcome to observe.
- Each step says whether it uses the network, whether it reads private data, and whether it changes shared state.
- The high-level plan holds one list that every cycle's Validation follows, so no cycle forgets a kind of step. The list used here, in order:
  1. the gate commands (build, static checks, full tests, formatter);
  2. the build for the other platform;
  3. the cycle's tests, each by name, each with its own pass line;
  4. coverage, with a floor for the packages the cycle touches (the floor catches untested code; the named tests are the measure);
  5. the owner's questions for the cycle, as named scenarios;
  6. every negative case the cycle implements, by the name of its test;
  7. fuzzing for a fixed short time, with proof that it ran;
  8. the built program: built into a scratch folder, asked its version, then driven by the process-level tests;
  9. the live checks, each with its count line required;
  10. the cross-check of each data table the cycle adds against its outside source;
  11. the privacy guard;
  12. clean-up: no process left running, and the pinned dependency still at its version.
- Later plans added a last step that checks each doc the cycle must have changed, after a doc left out of a plan became a drift.
- Every plan carries one standing rule beside the steps: no test, rule or Validation step is weakened to get a pass, and a live failure caused by the outside source is reported, not worked around.
- Each acceptance criterion maps to a step or to a test a step names.

**The question to ask of every step: can this pass without doing its work?**

Every row below passed, or would have passed, on a tree where the work was not done.

| Trap | Found by | Fix |
|---|---|---|
| A test filter that matches no test exits 0 (Go: `go test -run`). | Claude, while drafting | Require each named test's own pass line. |
| A fuzz run with no matching target ends with `PASS` (Go). | A reviewer running it | Require the lines the fuzzer prints while it works. |
| `git diff --exit-code` on a path that does not exist exits 0. | A reviewer running it | Check first that the path exists on the base branch. |
| A test name that existed before the cycle proves nothing about the cycle. | A reviewer | Give each tool or case a named subtest and require its line. |
| A test that runs under two protocol paths prints each subtest twice, so "at least two pass lines containing X" can be met by one case. | A reviewer | Name the subtests and require each. |
| A grep that proves old wording is gone matched wording the repository never held. | The reconciler, plan 20 | Run every grep on the tree as it is before the cycle. It must fail there. |
| A grep that proves a phrase is gone also searched the test files that assert it. | A reviewer | Exclude them, or count per file. |
| A count of "files searched" above 0 proves nothing about where the search ran. `git ls-files` run in a subfolder saw 24 files of 511. | A reviewer running it | Pin the folder the command runs in, and require a floor that only the whole tree meets. |
| A timed test step prints `(cached)` on a rerun (Go). | A reviewer | Add `-count=1`. |
| Deleting a running program succeeds, so it does not show the program exited (Git Bash on Windows). | A reviewer running it | Ask the process list. |
| `git diff --stat` does not say whether a file is new or changed. | A reviewer | Use `--name-status`. |
| The dependency tool deletes an unused requirement and picks the newest version for an unpinned import (Go: `go mod tidy`). | Claude, around the first run | A step that prints the pinned version. |

**Steps that are too strict**

- A step that asserts "nothing changed in package X" is safe only when the plan gives the implementer no reason to touch X. Three such steps had to be narrowed.
- A step that forbids "a fetched file left in the tree" by file name can forbid the project's own data file of the same name. Scope it by path.
- A test that compares the program's state with a snapshot the outside system writes must list the fields it compares. "Must equal the next snapshot" is false whenever the snapshot holds a field no event reports, and a rule "never weaken the comparison" then stops the cycle.

**Time**

- For every test in the default gate, ask "does this still pass in a month?". A test on the real clock against recorded data with dates in it goes red by itself. Give recorded data a recording time and a way to re-base it, and make the first run prove the re-base is on.
- Count the real waits in the test path (pacing, retry delays), and say how in-process tests avoid them, or an agent will invent a hidden switch.
- When a cycle grows the live suite, check its total against the ten-minute limit of one command. Split it by test pattern, and add a step that proves no live test is left out of the patterns.

**Live and private data**

- A live check asserts what must be true of any correct answer, never an exact count, and says what it means when the live source has no recent data.
- A promise such as "tests print counts only" must be a mechanism with its own test. Claude promised it while planning to reuse a harness that logged whole answers. Read the harness a plan reuses.
- A scenario's call must survive the real data, not only the fixture. An exact module name failed on a PC whose ship fitted another model.
- Before a check searches the repository for private values, run it once on the repository as it is. The first run showed it needed a precaution no reading had suggested: it blanks the repository's own address before it searches.
- A new default that reads private data changes every existing test helper. Pin what each helper passes in the first cycle that makes the default dangerous.

**Tests across cycles**

- For every "exactly N" test, ask which later plan changes N. A test of "zero tools" and one of "exactly one sort value" each failed a later cycle.
- When a plan sets import rules, walk each later plan's tests against them. For every kind of test a plan adds, name the package that may hold it. Tests that needed both sides of a boundary, or the network, had no legal home.
- Where the rules keep a test from importing a constant, the test's copy of it needs a test that holds the two together.
- Say where shared fixtures live when two test levels in different packages use the same ones.
- When a new rule needs a row in a file, check every stored fixture for that row.
- Name the old tests that will fail on purpose, by test and subtest, and say which of their cases stay true. Tell the implementer to look for others before the first full test run.

## 8. Measure and probe before pinning

The most reliable source of plan defects was a figure or a behaviour Claude assumed instead of measured. Each row is a probe that changed a plan.

| Before a plan... | Do this | What it changed here |
|---|---|---|
| depends on an outside API's behaviour | Probe it live and record the result where the plan can cite it. | One probe run replaced several conditional branches and overturned one assumption. Two short runs settled six open points before the run. |
| pins a rule of state that a test will assert against real data | Run a throwaway replay of the rule over the real files, printing counts only. | Of eight rules probed, four changed. Each would have stopped a cycle. |
| pins a "judge" that compares state with the real data | Run the whole judge by hand, its definition of a case included. | A term the judge rested on was never defined. |
| pins what a table copies from a source | Fetch the source and count. | The approved counts were another source's, and the licensed source keyed its rows differently. |
| types a name in a scenario | Check it against the source the table copies. | The source's names differed from the game's short names. |
| adds a property or text to an answer | Run every largest-answer test and read the headroom. | One tool was at 39,713 of 40,000 characters. Later one had 17 left of 45,000. |
| calls a new payload cheap | Compare it with the sizes of real answers. | One list was larger than any recorded answer, and the owner decided to hold it back. |
| pins a rule on a file another program writes | Probe how that program really writes it, by mode and by session, not only its current state. | An hour of probing after the run found three facts no plan held. |
| forgives a difference in what the user types | Measure the rule against real inputs the list lacks, not only for collisions inside the list. Codes and class letters are where to look. | Plan 24's rule quietly found the wrong kind of star. The cycle's own reviewer found it after the build, and plan 25 took the rule back. |
| cites a fact as "from the probes file" | Check that the fact is written there. | Coordinates were in a probe's output and never recorded. |
| acts on a reviewer's recalled fact | Probe it. | A module code a reviewer expected in the data was not there. |

A "What was measured" section then gives the implementer and the fix agent the numbers, and gives the owner the grounds for each limit.

## 9. The drift classes, as checks over a draft

The reconciler found 26 drifts or findings in these runs. They fall into classes that a writer can check before launch.

| Class | Times | Check |
|---|---|---|
| A size budget with unbounded lists in a row | 3 | When a plan sets a size limit on an answer, bound every list in a row and say how a trim is shown. |
| An output field with no slot to carry its value | 3 | For every output field, name the domain field it comes from. |
| A wrong type for a kind of value the project already types | 3 | Grep the merged code for that kind of value. |
| An answer that depends on what was read or asked before | 2 | List every input older than the point the answer starts from. If a targeted fix fails twice, find the rule that makes the promise true by construction. |
| An earlier test that asserts a state a later cycle changes on purpose | 2 | For every "exactly N" test, ask which later plan changes N. |
| An import rule a later cycle's tests cannot live within | 2 | Walk each later plan's tests against the import rules. |
| A shared helper shaped by its first user | 2 | Say what the second user needs from it. |
| A doc missing from the plan's list of changes, or a doc row the plan names that does not exist | 2 | List every doc that says what is built. Check that each row a plan names exists. |
| A Validation check that cannot fail | 1, of two steps | Run it on the tree as it is before the cycle. It must fail there. |
| A builder from an earlier cycle that cannot express what the later plan needs | 1 | For each "the builder from cycle N", read what it takes. |
| A mechanism the plan's text promises and the earlier code lacks | 1 | For each promise in a text, name what carries it. |
| A name that collides with an existing one | 1 | Grep the package. |
| "Comes from package X", and X does not export it | 1 | Check the export and the import rule. |
| A kind listed as new that already exists | 1 | Grep for it. |
| A freeze an earlier plan set on a field | 1 | Ask of each freeze which later plan needs the field differently. |

## 10. Reviewing a plan before launch

**Who reviews, and how**

- A separate agent: Opus at `xhigh` under the owner's rules for subagents, and Fable at `xhigh` for the first set, on the owner's request. It is given the plans and the code, not Claude's conclusions.
- **Tell the reviewer to run experiments, and say so in the brief.** The findings a read could not reach all came from running the plan's own commands.
- **Since 2026-12-10, by the owner's rule, a plan review does no trial build.** The review of plan 27 was asked for five trial parts, which came to a rough build of most of the cycle, and most of what it found needed none. A reviewer reads the plan against the code and runs existing commands, the plan's Validation steps on today's tree among them. A trial is a rare exception, for one thing that decides whether the plan can work at all, and the owner is told first. The next point is how the reviews of plans 21 to 26 were done, kept for the record.
- **Ask it to prototype the riskiest claim in a throwaway worktree.** For plan 21 a trial build showed that an answer budget could not be met, and which stored fixture a new rule broke. For plans 24 and 25 it said exactly which old tests would break; they were the ones the plan named and no other, and both runs had no drift. For plan 25 it also caught a regression in how suggested names were ranked.
- A reviewer told to stay out of a running workflow's worktree can still measure: it copied the packages to a scratch module and ran the tests there.
- **For a large set, split the review.** For ten plans: one reader of all ten for what crosses a plan boundary, and two readers in depth with experiments on five plans each. They found mostly different things, and the four findings two of them shared confirmed each other.

**What the reviews found**

| Reviewed | Reviewers | Found |
|---|---|---|
| The seven plans of milestone 1 | 2 | The defects behind most of section 7's table |
| Plan 08 | 1 | 6 findings |
| Plans 09 and 10 | 1, two rounds | 2 blockers, 16 smaller points; all but one nit were real |
| The high-level plan of milestone 2 | 1 | 4 blockers, 22 smaller points; every code claim held |
| The ten plans of milestone 2 | 3 | 5 blockers, about 40 smaller points; every blocker held |
| Plan 21 | 1, two rounds, with a trial build in the second | 7 findings in the first round; the budget that could not be met in the second |
| Plan 22 | 1, with a trial of its three riskiest parts | 5 findings. The amendments made after its two stops were read by no reviewer |
| Plan 24 | 1, with a trial build | No blocker; two corrections to what a description would say |
| Plan 25 | 1, with a trial build | Every figure of the plan held on the real code |

No review of plan 23 before its launch is recorded in the sources read here. It is also the one plan that carries an "As built" note, for a contract its own cycle's review had to change. That is one case, not a finding.

**Handling the findings**

- Verify each finding against the code, and against the live source when it is about the source, before changing the plan.
- Add a finding to the plan only when it changes what is built or how it is verified.
- For many edits across many plans, list exact replacements in a file and apply them with a script that refuses a miss. About 110 edits across ten plans went in that way, and the list was easy to hand back to the reviewers.
- **A second round is cheap when the same reviewer is resumed.** It keeps its context and checks only the fixes and the new text.
- **An amendment made after a stop is new plan text and needs the same independent read.** Both of Claude's amendments to plan 22 went back into the run unread, and each exposed the next finding. Brief that reviewer to look for every case of the class the checker found, not to confirm the fix.

## 11. Launching, stops and relaunches

**Before an unattended launch**

- Everything the plans cite is committed and pushed on the base branch.
- Run the base branch's own gates and live checks. Probe the live source for what the new live tests will assert. Both took minutes before plan 24 and removed the two likeliest overnight failures.
- Read how the workflow script hands each argument to the agents. Grep the script for the argument's name.
- `testNotes` hold the gate commands, the foreground and timeout rule, and anything that may not run on the PC during the run.
- A fresh `launchMessageNote` says what the owner's latest message is, that it asks nothing of the agents, and that it permits no agent to skip a review or a check.
- Tell the owner that CI is skipped, that one standing pull request to the main branch will appear, and that it is merged with a merge commit.
- The owner's own running copy of the product has a name the Validation steps do not look for. A step that fails on any process of the product's name, whoever started it, otherwise stops the owner from using the product during a run.

**The review round limit**

- Three rounds were tight for a large cycle whose fixes change behaviour. Cycle 13 used three rounds on one finding and stopped. The rest of that run and the runs `tuning` and `refused-names` are recorded as launched with five. Cycles 14 to 20 used 2 to 4 of them, and cycle 25 used 3.

**After a stop**

- When a cycle stops at the round limit: verify the open finding, fix it on the cycle branch, run the gates and the affected Validation steps, merge the sub-PR into the feature branch on the owner's word, write the as-built rule into the plan, then relaunch.
- When the reconciler stops on a plan: put the decision to the owner with a recommendation, amend the plan, and from the second stop on have an independent reviewer read the amended plan before the relaunch (the owner's guidance, section 2).
- Each sentence added to a plan after a stop is new surface for the checker.
- Keep the arguments the same on a relaunch, apart from the note.

## 12. After a run

- **The run's report is not proof.** Claude checks the merged branch before telling the owner it is done: the gates, the live tests, a read of every changed text the model sees, the privacy guard, and that no process is left running.
- **Review nits are sorted before they are left.** A wrong description is fixed. Each finding is verified first.
- **The plans are copied into the repository as a record** (`docs/plans/` here), with an index of run, pull request and merge commit. The working copies stay uncommitted during a run, because the run edits them. A copy is unchanged except for paths of the owner's PC.
- **A plan is a record of what a cycle was asked to build.** It is not updated when a later cycle changes what it built. Where a cycle's review changed a contract of its own plan, the plan gets a note marked "As built".
- **The status document says what ran, what merged and what is next,** so a new session can resume from it.
- **New lessons are written down the day they are learned.** This document exists because a running list was kept from the first plan set on.

## 13. What Claude would put in the skill

These are suggestions, not the owner's decisions.

1. **Read the workflow first.** One step that reads the workflow's script and prompts for who reads the plan, what is copied verbatim, where the plan file is staged and what stops a cycle. Section 3 is the list of questions to answer.
2. **The plan skeleton of section 5,** with the table of what each section is for.
3. **A high-level plan for a set of plans,** with the Validation list every cycle follows and the table of what crosses each cycle boundary.
4. **A probe step before drafting.** For every figure, limit, outside behaviour and real-data rule in the plan, either a measurement in "What was measured" or the plain statement that it is not measured. Section 8 is the list.
5. **The contract checks of section 6 and the drift checks of section 9 as one pass over the draft,** each a question with a grep or a command behind it.
6. **The Validation rules of section 7.** The central question, "can this pass without doing its work?", and "run every check on the unchanged tree; it must fail there". The trap table is an example list per language and shell, to be extended by each project.
7. **A review step that cannot be skipped,** with a brief that asks it to read the plan against the code and to run existing commands, and no trial build (the owner's rule of 2026-12-10), a split for large sets, and a second round by the same reviewer after fixes.
8. **A decisions step.** Open decisions go to the owner one at a time with a recommendation, and the plan cites the recorded decision.
9. **A pre-launch checklist** (section 11) and **what to do after each kind of stop.**
10. **A place for lessons,** so that each project's run adds to its own trap list.

What the skill should not do, in Claude's view:

- Fix a plan's length. Plans from 199 to 507 lines all merged. What mattered was that every criterion had a test or a step.
- Prescribe exported signatures. The six-names rule of plan 25 is the model: fix a name only where two parts meet at it.
- Treat a clean run as proof of a good plan (section 1, the last point).

## 14. What the evidence does not settle

- **One long run against several short ones.** The owner chose one run twice. The ten-plan run needed three legs and one hand fix; whether two runs with a check between them would have cost less was never tried.
- **How much review is enough.** Every reviewed set still drifted, and the two plan amendments that went in unreviewed both failed. No plan set was launched with no review at all, so the saving is not measured.
- **Whether drift fell because of the reviews or because later plans were written against existing code.** Both changed at once.
- **Whether the long "Read first" lists, by file and function, earn their length.** No run tested a plan without one.
- **Validation fix rounds for cycles 11 to 20 and 22.** They are not in the sources read for this document. The run reports and the status document of the project may hold them.
- **All of it comes from one project:** a Go server with no frontend, on Windows, with CI skipped and a single owner. A project with a frontend, CI or several reviewers will meet traps this list does not have.

## 15. Sources

- The running list of lessons Claude kept from 2026-12-04 on, in its memory for this project.
- The eight run reports written by the workflow, one for each run named in section 1. They are on the gaming PC, outside the repository.
- `docs/plans/`: the 25 plans as run, with their index.
- `docs/plan.md`, section 7 (the test levels and the Validation list) and section 12 (what the reviews changed); `docs/plan-milestone-2.md`, sections 11 and 12 (the Validation list and the table of what crosses a cycle boundary) and section 18.
- `docs/decisions.md`: the owner's decisions, in order, with the guidance on the per-cycle plans under 2026-12-04.
- `docs/status.md`: what each run did and where the work stands.
- The `run-pr-cycles` skill's own section "Writing and reviewing a plan".
