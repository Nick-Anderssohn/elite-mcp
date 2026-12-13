---
name: rebuild-stable
description: Build the owner's own copy of the elite-mcp server, elite-mcp-stable.exe, again from the latest main, test it, put it in place of the old copy and record it. Use only when the owner asks for it in this conversation, for example "rebuild the stable copy", "update my stable build", or "I merged the PR, pull main and rebuild stable". Never use it as a step of other work, in a PR cycle, or because main has moved.
---

# rebuild-stable

The owner uses a copy of the server that development never touches: `%LOCALAPPDATA%\Programs\elite-mcp\elite-mcp-stable.exe`, which the Claude desktop app starts. It is always built from `main`, in a clean checkout, and its version is `main-<short commit>`. The development build is `bin/elite-mcp.exe` in a checkout; the two never share a path. Why it is set up so: `docs/decisions.md`, "The owner's own copy of the server".

Run every command with the Bash tool, with a timeout of 600000 ms for a build or a test. Shell variables do not last between calls, so each block sets its own. `<scratchpad>` is this session's scratchpad folder, written `C:/...`; `<sha>` is the short commit step 1 prints.

## Rules

- Never stop a running `elite-mcp-stable.exe`. Windows lets a running program be renamed, though not overwritten, and the swap rests on that.
- Nothing takes the place of the stable copy until every test of step 3 has passed on that same file.
- Never print the contents of the Claude desktop app's config file. This process does not need it: the path the app starts does not change.

## 1. Look before building

From the root of the checkout:

```sh
git fetch origin
git log --oneline -1 origin/main
git rev-parse --short origin/main
gh pr list --base main --state open
git status --short --branch
"$LOCALAPPDATA/Programs/elite-mcp/elite-mcp-stable.exe" --version
tasklist //FI "IMAGENAME eq elite-mcp.exe"
```

- **The stable copy is already `main-<sha>`:** say so and stop.
- **The owner said they merged a pull request and it is still open:** say so and ask. If one is open and the owner said nothing of it, go on, and say in the report that its work is not in the new copy.
- **An `elite-mcp.exe` is running, or a PR cycle run is in progress:** stop and tell the owner. The tests start programs of that name, and a run fails on one it did not start.

Then bring the working branch level with `main`, when it has no uncommitted change:

```sh
git merge --ff-only origin/main
```

If it refuses because the branch has commits of its own, leave the branch as it is and say so. The build does not depend on it.

## 2. Build the candidate in a clean checkout of main

```sh
S="<scratchpad>/stable"
mkdir -p "$S" && git worktree add --detach "$S/src" origin/main
V="main-$(git -C "$S/src" rev-parse --short HEAD)"
env -C "$S/src" go build -ldflags "-X github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo.Version=$V" -o bin/elite-mcp.exe ./cmd/elite-mcp
"$S/src/bin/elite-mcp.exe" --version
```

The last line must print `elite-mcp main-<sha>`. The candidate is named `bin/elite-mcp.exe` because the tests' `-exe` flag is read from the root of the module.

## 3. Test the candidate

The child-process tests, then the live tests against Spansh, then the state tools on the real journals. All are read-only.

```sh
S="<scratchpad>/stable"
t() { name=$1; shift; env -C "$S/src" go test ./cmd/elite-mcp -v "$@" > "$S/$name.log" 2>&1; echo "$name: exit $?, pass $(grep -cE '^ *--- PASS' "$S/$name.log"), fail $(grep -cE '^ *--- FAIL' "$S/$name.log")"; grep -E '^--- ' "$S/$name.log" | grep -E 'SKIP|TestLive(Scenarios|FromCurrentSystem|RefusedNames|State) '; }
t child -args -exe=bin/elite-mcp.exe
t live -run '^TestLive(Scenarios|FromCurrentSystem|RefusedNames)$' -args -live -exe=bin/elite-mcp.exe
t state -run '^TestLiveState$' -args -journal -exe=bin/elite-mcp.exe
tasklist //FI "IMAGENAME eq elite-mcp.exe"
tasklist //FI "IMAGENAME eq elite-mcp.test.exe"
```

It passes when:

- each of the three exits 0 with no `FAIL`;
- `child` skips only the four live tests, which need their flags;
- `live` shows `--- PASS` for its three tests and `state` for `TestLiveState`. A pattern that matches no test also exits 0, so look for the names;
- neither `tasklist` finds a program left running.

On a failure, stop here: the stable copy has not been touched. Read the log in `$S`, tell the owner which test failed and why, and say whether it is the code or only Spansh not answering. A live test may be run again once for the second.

If `main` has gained a live test of the built program that is not named here, run it too and add it to this step.

## 4. Swap

```sh
S="<scratchpad>/stable"
D="$LOCALAPPDATA/Programs/elite-mcp"
C="$S/src/bin/elite-mcp.exe"
tasklist //FI "IMAGENAME eq elite-mcp-stable.exe"
cp "$C" "$D/elite-mcp-stable.new.exe" && cmp "$C" "$D/elite-mcp-stable.new.exe" &&
  { [ ! -e "$D/elite-mcp-stable.previous.exe" ] || mv "$D/elite-mcp-stable.previous.exe" "$D/elite-mcp-stable.older.exe"; } &&
  mv "$D/elite-mcp-stable.exe" "$D/elite-mcp-stable.previous.exe" &&
  mv "$D/elite-mcp-stable.new.exe" "$D/elite-mcp-stable.exe" && echo swapped
"$D/elite-mcp-stable.exe" --version
"$D/elite-mcp-stable.previous.exe" --version
ls -la "$D"
```

It must print `swapped`, then the new version, then the version that was stable before. If it stops part way, put the old names back, so that `elite-mcp-stable.exe` is there, before anything else.

Only then remove the copy two versions back and the checkout:

```sh
S="<scratchpad>/stable"
rm -f "$LOCALAPPDATA/Programs/elite-mcp/elite-mcp-stable.older.exe"
git worktree remove --force "$S/src" && git worktree prune
git worktree list
```

If the older copy cannot be removed because it is still running, leave it and tell the owner.

**To go back** to the copy before, on the owner's word: rename `elite-mcp-stable.exe` to another name, rename `elite-mcp-stable.previous.exe` to `elite-mcp-stable.exe`, and have the owner restart the app.

## 5. Record it

In `docs/status.md`, add to the newest entry of the ordered list, in the manner of the rebuilds recorded there: the merge commit and the pull request, the new version, what it passed with the counts, the version now kept as the previous copy, and that the owner restarts the app. Correct any sentence that still gives the old version as the owner's copy.

Commit it on the working branch, never on `main`, and run the privacy guard before pushing:

```sh
go test ./internal/livecheck -run '^TestGuard$' -v -args -journal 2>&1 | grep -E 'guard:|^(ok|FAIL)'
```

With `hits=0`, push. With any hit, stop for the owner and change nothing to clear it.

## 6. Report

Tell the owner, in a few lines: that they must restart the Claude desktop app, since the copies that are running are still the old version; the new version and the one kept beside it; what was tested; what is new in it for them, above all tools that were added or removed; and anything step 1 found that is not in it.
