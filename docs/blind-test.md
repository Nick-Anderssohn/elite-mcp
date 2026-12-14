# Blind test of the tool descriptions

**Status:** run by Claude on 2026-12-06, on the owner's word, against `main` at `b7ed7c4`. Its findings were built as cycle 24. Slimmed on 2026-12-13 to the method, for a repeat after a tuning cycle; the results and findings, as they stood, are in git at `2ee39ee`.

The test is a check of the tool descriptions: a reader who has only the server's instructions and tool list writes the call it would make for each question, and the calls are made against the built server. A wrong tool or a wrong argument is a finding about a description.

## How it was run

**The readers.** Ten fresh agents, on Opus at the `xhigh` effort setting, each given two files that hold the server's instructions and, for each of the 20 tools, its name, description and input schema (84,000 characters), exactly as the built program lists them. Each was told to read nothing else and to call no tool, and to write for each question the calls it would make, why, and what in the descriptions left it unsure. An agent of the general kind starts with this project's `CLAUDE.md` in its context, which describes the tools; the read-only search agent does not, so that kind was used. This was checked before the test.

**Round 1.** The 50 questions of `docs/acceptance-questions.md`, ten to a reader, mixed over the tools. The questions were given new numbers, because an id such as `S1` or `M1` names its tool. S1 and S6, which differ only in naming a system, went to different readers.

**Round 2.** Thirty new questions, six to a reader, written by Claude as a player would type them: slang (`mats`, `G5 dirty drives`), a ship named instead of a pad size, questions that take two calls, and questions no tool can answer. Round 2 was added because round 1 alone is a weak test: the reference call of 26 of the 50 questions is an example in its tool's description (nine of them the empty call of a tool with no arguments).

**Making the calls.** A throwaway harness in a scratch worktree made each call against the built program. It is not committed; the worktree is removed. A search was asked against the real Spansh, by a program given the hand-built journal folder whose player is in Sol. A state question was asked against its scenario's own hand-built folder, moved in time. No program read the real journal folder. In round 1 each answer was judged by its scenario's own `Check`, and by a row where the scenario wants one. The harness was first run on the scenarios' own calls: 50 of 50 passed. Round 2 has no checks: Claude judged each call by the schema and by what came back.

## Limits of this test

- **The readers were careful ones.** Opus at `xhigh` reads every line. A lighter or faster model may go wrong where these only hesitated, and the doubts the 2026-12-06 readers wrote, in its findings at `2ee39ee`, are the best guide to where.
- **Only the call was judged.** How a model reads an answer was not tested. The misreading of `as_of` in live use would not have shown here. The owner's check covers that.
- **The tool list was read from a file**, not offered as live tools, and each reader saw six or ten questions at once.
- **Round 2's questions were written by Claude**, who knows the descriptions. They have no checks, and a scenario's folder does not always hold what a question asks about: the folders have no multi-cannon and no limpet controller, so H3 and J5 were judged by the call alone.

## What is kept

The harness, the readers' calls and the results of both rounds are in the git-ignored folder `plans/blind-test/`, on the owner's PC only. If the test is to be repeated after a tuning cycle, that cycle could add the harness as a test behind a flag, with round 2's questions as scenarios with checks of their own.
