# elite-mcp

A local [Model Context Protocol](https://modelcontextprotocol.io) server that lets Claude answer Elite Dangerous questions while you play.

**Status: server skeleton.** The server starts and speaks MCP over stdio, but it has no tools yet. The research and decisions so far are in [`docs/`](docs/).

## What it will do

1. **Filtered searches** through public community APIs (Spansh first): station services nearby, bodies and planets, commodity markets, ships and modules for sale.
2. **Player state** read from the game's local journal files: materials and cargo, location and current ship, engineering progress, missions, ranks and fleet.

Searches come first; player state follows.

## How it runs

A single Go program that Claude Desktop or Claude Code starts on the same PC as the game and talks to over stdio. It is built on the official [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk).

## Where to look

- [`docs/status.md`](docs/status.md): current state and next steps.
- [`docs/decisions.md`](docs/decisions.md): what has been decided and why.
- [`docs/research/`](docs/research/): the research behind those decisions.
