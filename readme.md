# D&AI

A local-network web app for in-person, time-limited tabletop RPG sessions where an LLM acts as the Game Master.

## Features

- **LAN-first design** — runs locally, no cloud dependencies required
- **Three difficulty presets** — configurable character sheets and GM rigor (level1/2/3)
- **Real-time communication** — Server-Sent Events for live narrative updates
- **Browser-based UI** — separate views for the Game Master and players
- **Text-to-speech** — optional narration of generated content

## Tech Stack

- **Backend:** Go 1.24+ (standard library + go-chi/chi/v5)
- **Frontend:** Vanilla HTML / CSS / JavaScript
- **LLM integration:** Pluggable HTTP client (local or remote providers)
- **Build:** Native compilation, zero external binary dependencies

## Prerequisites

- Go 1.24 or later
- A modern web browser

## Quick Start

```bash
# Clone and enter the project
cd dandai

# Build
go build ./...

# Run with a preset (default: level1)
./dandai -preset=config/presets/level1.json
```

The server listens on `http://localhost:8080` by default. Open that address in your browser.

### CLI flags

| Flag | Default | Description |
|------|---------|-------------|
| `-addr` | `:8080` | HTTP listen address |
| `-preset` | `config/presets/relaxed.json` | Path to a session preset JSON file (options: relaxed, standard, hardcore) |

## Project Layout

```
dandai/
├── cmd/server/main.go        # Application entry point
├── config/
│   ├── config.json             # Default configuration (copy of level1)
│   └── presets/                # Difficulty presets
│       ├── relaxed.json    # Relaxed
│       ├── standard.json   # Standard
│       └── hardcore.json   # Hardcore
├── internal/
│   ├── api/router.go           # Chi HTTP routes
│   ├── config/config.go        # Config loader
│   ├── domain/session.go       # Core domain types
│   ├── engine/engine.go        # Game mechanics
│   ├── llm/llm.go              # LLM client abstraction
│   ├── orchestrator/           # Session lifecycle manager
│   ├── pacing/pacing.go        # Narrative pace control
│   └── store/store.go          # In-memory session storage
├── web/
│   ├── index.html              # Landing page
│   ├── master.html             # Game Master room
│   ├── player.html             # Player room
│   ├── css/styles.css          # Shared styles
│   └── js/                     # Client-side modules
│       ├── api.js
│       ├── sse.js
│       ├── tts.js
│       ├── setup.js
│       ├── master.js
│       └── player.js
├── go.mod
├── go.sum
├── .gitignore
├── README.md
└── LICENSE
```

## Development Notes

- All code identifiers, JSON keys, API routes, and comments are in English (per project conventions).
- User-facing UI labels in `web/` are in Spanish.
- Only dependency: `github.com/go-chi/chi/v5`. Everything else is the Go standard library.
- Run `go vet ./...` before committing.

## License

MIT — see [LICENSE](LICENSE) for details.
