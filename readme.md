# D&AI

A local-network web app for in-person, time-limited tabletop RPG sessions where an LLM acts as the Game Master.

## Features

- **LAN-first design** — runs locally, no cloud dependencies required
- **Three difficulty presets** — configurable character sheets and GM rigor (relaxed, standard, hardcore)
- **Real-time communication** — Server-Sent Events for live narrative updates
- **Browser-based UI** — separate views for the Game Master and players
- **Text-to-speech** — optional narration of generated content

## Tech Stack

- **Backend:** Go 1.27+ (standard library + go-chi/chi/v5)
- **Frontend:** Vanilla HTML / CSS / JavaScript
- **LLM integration:** Pluggable HTTP client (local or remote providers)
- **Build:** Cross-platform compilation via Makefile

## Preset Levels

| Preset | Description |
|--------|-------------|
| `relaxed` | Higher HP, more inventory slots, lenient skill checks. Ideal for new players. |
| `standard` | Balanced difficulty with moderate limits. Recommended for most groups. |
| `hardcore` | Tighter attributes and HP, fewer inventory slots, stricter GM rulings. For experienced players. |

## Prerequisites

- Go 1.27 or later

## Building

### Using Makefile (Recommended)

| Target | Description |
|--------|-------------|
| `make build` | Build for the current platform → `./dandai` |
| `make build-linux` | Cross-compile for linux/amd64 → `bin/dandai-linux` |
| `make build-darwin` | Cross-compile for darwin/amd64 → `bin/dandai-darwin` |
| `make build-windows` | Cross-compile for windows/amd64 → `bin/dandai-windows.exe` |
| `make test` | Run all tests with coverage |
| `make clean` | Remove built binaries |

```bash
# Build for current platform
make build

# Or cross-compile for other platforms
make build-linux
make build-darwin
make build-windows
```

### Manual Build

```bash
go build -o dandai ./cmd/server/
```

## Running

```bash
./dandai [-preset=<path>] [-addr=:8080]
```

| Flag | Default | Description |
|------|---------|-------------|
| `-preset` | `config/presets/relaxed.json` | Path to a preset JSON file (relaxed, standard, or hardcore) |
| `-addr` | `:8080` | HTTP listen address |

Example:

```bash
./dandai -preset=config/presets/hardcore.json
```

The server listens on `http://localhost:8080` by default. Open that address in your browser.

## Project Layout

```
dandai/
├── cmd/server/main.go        # Application entry point
├── config/
│   └── presets/              # Difficulty preset files
│       ├── relaxed.json      # Relaxed difficulty
│       ├── standard.json     # Standard difficulty
│       └── hardcore.json     # Hardcore difficulty
├── internal/
│   ├── api/router.go           # Chi HTTP routes
│   ├── config/config.go        # Config loader
│   ├── domain/session.go       # Core domain types
│   ├── engine/engine.go        # Game mechanics
│   ├── llm/llm.go              # LLM client abstraction
│   ├── orchestrator/           # Session lifecycle manager
│   │   ├── orchestrator.go
│   │   ├── orchestrator_test.go
│   │   ├── sessions.go
│   │   └── sessions_test.go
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
├── Makefile                    # Build and test shortcuts
├── go.mod
├── go.sum
├── .github/workflows/          # GitHub Actions CI (lint + tests)
│   └── test.yml
├── .gitignore
├── README.md
└── LICENSE
```

## Testing

Run all tests with coverage:

```bash
make test
```

Tests use [testify](https://github.com/stretchr/testify) assertions and span 8 packages across `internal/`.

## License

MIT — see [LICENSE](LICENSE) for details.
