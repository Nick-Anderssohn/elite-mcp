# elite-mcp

elite-mcp lets the AI app on your PC answer Elite Dangerous questions while you play. It searches [Spansh](https://spansh.co.uk), the community's database of stations, markets, bodies and systems, and it reads your own state, such as your ship, materials and missions, from the journal files the game keeps on your PC. It only reads: it changes nothing in the game or on any website. It is a [Model Context Protocol](https://modelcontextprotocol.io) server, so it works with Claude, and with other apps that can start one on your PC.

You can ask:

- "Where is the nearest raw material trader with a large landing pad?"
- "Where is the cheapest Tritium near Sol with at least 1,000 in stock?"
- "What engineering does my frame shift drive have?"
- "How much Arsenic do I have, and how much more can I hold?"
- "Which engineers have I unlocked, and at what rank?"

A search that names no system starts from the system you are in. [`docs/tools.md`](docs/tools.md) says what each of the thirty-three tools does.

## Install

You need a PC with 64-bit Windows (x64), where you play the game. There is nothing else to install.

### Claude desktop app

1. Download [`elite-mcp.mcpb`](https://github.com/Nick-Anderssohn/elite-mcp/releases/latest/download/elite-mcp.mcpb).
2. Double-click the file. Or open Settings, then Extensions, in Claude, and drag the file onto that page. In some versions the page is under Settings, Desktop app, Manage beside Extensions.
3. Choose Install. Leave the journal folder empty, unless you have moved your journals.
4. Ask Claude: "Where am I right now?"

### Every other app

Download [`elite-mcp-windows-amd64.zip`](https://github.com/Nick-Anderssohn/elite-mcp/releases/latest/download/elite-mcp-windows-amd64.zip) and unpack it into a folder you will keep. The examples use `C:/Games/elite-mcp`. Put your own folder in its place, and write the path with forward slashes.

The steps below follow each app's own documentation. They have not been tested with elite-mcp.

**Claude Code.** Run:

```sh
claude mcp add --scope user elite-mcp -- C:/Games/elite-mcp/elite-mcp.exe
```

**ChatGPT desktop and Codex.** The two share one list of servers, in `~/.codex/config.toml`. In ChatGPT, open Settings, MCP servers, Add server. Give it the name `elite-mcp`, choose STDIO, and enter `C:/Games/elite-mcp/elite-mcp.exe` as the command. Then choose Save, and Restart. For Codex alone, run:

```sh
codex mcp add elite-mcp -- C:/Games/elite-mcp/elite-mcp.exe
```

ChatGPT desktop has an [open bug](https://github.com/openai/codex/issues/38162): the tools of a server on your PC may not appear in chats.

**Cursor.** Put this in `~/.cursor/mcp.json`, which is in your Windows user folder. If the file already lists servers, add only the `elite-mcp` part to them.

```json
{
  "mcpServers": {
    "elite-mcp": {
      "command": "C:/Games/elite-mcp/elite-mcp.exe"
    }
  }
}
```

**VS Code.** Open the Command Palette and run `MCP: Add Server`. Choose Command (stdio), and enter `C:/Games/elite-mcp/elite-mcp.exe`.

**LM Studio.** Open the Program tab, choose Install, then Edit `mcp.json`. Add the same text as for Cursor.

**Any other app** that can start an MCP server over stdio: give it the path of `elite-mcp.exe` as the command. It needs no arguments.

### Is the download safe?

The downloads are not signed, so Windows may warn you about them. To check that your file is the one the release holds, open PowerShell in your download folder and run:

```powershell
Get-FileHash elite-mcp.mcpb
```

Compare the result with the line for that file in [`SHA256SUMS.txt`](https://github.com/Nick-Anderssohn/elite-mcp/releases/latest/download/SHA256SUMS.txt). Capital and small letters count as the same. GitHub builds the files from the code in this repository.

### Updating

New versions come out on the [releases page](https://github.com/Nick-Anderssohn/elite-mcp/releases), and you install each one yourself. To be told of them, choose Watch, Custom, Releases at the top of this page on GitHub.

- **Claude desktop app:** download the new `elite-mcp.mcpb` and open it as you did the first time, without removing the old one. Claude then offers to update it.
- **Every other app:** close the app, put the `elite-mcp.exe` of the new zip in place of the old one, and start the app again. The app's settings stay as they are.

## The journal folder

The game writes its journal files to `Frontier Developments\Elite Dangerous` in your Saved Games folder. elite-mcp finds that folder by itself, and only reads it.

If your journals are somewhere else, name the folder that holds the `Journal.*.log` files. In the Claude desktop app, set it in the extension's settings. In any other app, add the argument `--journal-dir=` and the full path of the folder. In a JSON file that is:

```json
{
  "mcpServers": {
    "elite-mcp": {
      "command": "C:/Games/elite-mcp/elite-mcp.exe",
      "args": ["--journal-dir=D:/Games/Journals"]
    }
  }
}
```

## What leaves your PC

- **To Spansh:** each search, with what you asked for and the name of the system it starts from, which can be the one you are in. A search by Powerplay role that names no Power also sends the name of the Power you are pledged to. A route also sends the figures of the ship it is for: its masses, fuel tank, drive and booster figures, and tonnes of cargo. Nothing else from your journals is sent there. Your commander's name, your account and your ships' names are never sent there. Each request also says that it comes from elite-mcp, and which version.
- **To your AI app:** every answer, and so to the company behind its model. An answer can hold your commander's name and your ships' names and idents.
- **To this project:** nothing.

## Problems

- **The AI does not use the tools.** Restart the app fully, then ask again and name elite-mcp in your question.
- **It cannot find your journals, or does not know where you are.** Start the game once on this PC. If you have moved your journals, set the journal folder as above.
- **A search fails.** Spansh may be down. Try again later.
- **An answer looks out of date.** Players report Spansh's data, so it can be hours or days old. The game writes some of its files only when you open a certain screen. Each answer says how old it is.
- **Every tool appears twice.** The server is set up twice in one app. Remove one of the two.
- **Claude still runs an older copy after you installed the bundle.** If you once added a server named `elite-mcp` to Claude's settings by hand, Claude runs that one and not the bundle. Remove it under Local MCP servers, on the Extensions page, and restart Claude.

If that does not help, [open an issue](https://github.com/Nick-Anderssohn/elite-mcp/issues). Please do not paste journal lines or attach journal files: they hold your commander's name and your account id.

## Building and contributing

You need [Go](https://go.dev/dl/) 1.27 or newer.

```sh
go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp
go test ./...
```

There are no downloads for Linux, macOS or Windows on ARM, but the program builds there. On Linux and macOS it cannot find the journal folder by itself, so give it `--journal-dir`.

Bug reports and ideas are welcome as issues. As above, keep journal lines and files out of them, and out of code and tests. [`CLAUDE.md`](CLAUDE.md) holds the rules the code follows, [`docs/status.md`](docs/status.md) the current state, and [`docs/decisions.md`](docs/decisions.md) what has been decided and why.

## Licence

elite-mcp is under the [Apache License 2.0](LICENSE). [`NOTICE`](NOTICE) credits the projects whose data it copies, and [`THIRD_PARTY_LICENSES.txt`](THIRD_PARTY_LICENSES.txt) holds the licences of the code inside the program.

Elite Dangerous and its game data belong to Frontier Developments plc and are not covered by this licence. This project is not affiliated with or endorsed by Frontier Developments.
