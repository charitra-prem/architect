# Architect

A meta-programming interface for codebase observability and control. Maps files to components, components to domains, and tracks changes at the feature level rather than the file level.

## Problem

Developers think in systems and features, but tools show files and diffs. Architect bridges this gap.

## Installation

```bash
go build -o architect ./cmd/architect
# Optionally move to PATH
mv architect /usr/local/bin/
```

## Quick Start

```bash
# 1. Initialize in your project
cd your-project/
architect init

# 2. Edit .architect/system.yaml to define your architecture
# See example in prem-app/.architect/system.yaml

# 3. Generate index
architect index

# 4. View your system
architect status
```

## Example Output

```
Domain Distribution:
  Domain              Files  Components  Layers
  ──────────────────────────────────────────────────
  extensions            348           2  service
  ui                    250           6  ui
  transcription         101           4  service, worker, connector

audio ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ 48 files
│ "Audio capture, processing, and enhancement"
│
├─● audio_enhancement [worker] (16 files)
│   Noise suppression, echo cancellation, gain control
│   Depends on: audio_capture
```

## system.yaml Schema

```yaml
project:
  name: MyProject
  description: Brief description

layers:
  - api
  - service
  - data
  - worker

domains:
  example_domain:
    description: What this domain does
    components:
      example_component:
        description: What this component does
        layer: service
        files:
          - src/example/**
        exports:
          - ExampleClass
        depends_on:
          - other_component

flows:
  example_flow:
    name: Example Flow
    description: How data moves
    steps:
      - example_domain/example_component
```

## Commands

### `architect init`
Creates `.architect/` directory with template `system.yaml`

### `architect index`
Scans filesystem and generates `index.json` mapping files to components

### `architect status`
Shows domain view of your system architecture

### `architect daemon start`
Starts the file watcher daemon that:
- Monitors file changes in real-time
- Provides IPC interface for live updates
- Broadcasts change events to connected clients

### `architect daemon stop`
Stops the running daemon

### `architect daemon status`
Checks if daemon is running

## Current Status

**Phase 1 MVP ✅ Complete**
- [x] system.yaml parser with validation
- [x] Index engine (glob matching + index.json generation)
- [x] `architect init` command
- [x] `architect index` command
- [x] Domain view renderer
- [x] `architect status` command
- [x] Tested on real codebase (prem-app: 10 domains, 37 components, 2633 files)

**Phase 2: Live Updates ✅ Complete**
- [x] Daemon with file watcher (fsnotify)
- [x] IPC server (JSON-RPC 2.0 over Unix sockets)
- [x] Real-time file change detection
- [x] PID file management
- [x] daemon start/stop/status commands
- [x] Event broadcasting to connected clients

**Phase 3: Neovim Integration (Next)**
- [ ] Neovim plugin with `<space><space>` trigger
- [ ] IPC client in Lua
- [ ] Floating window UI
- [ ] Real-time view updates

See [the full plan](/Users/chati/.claude/plans/composed-questing-parnas.md) for complete roadmap.

## Real-World Example

Architect is currently being used to map **prem-app**, an AI-powered meeting transcription app:

- **10 domains**: audio, transcription, llm, ui, integrations, data, platform, extensions, analytics, media
- **37 components**: From low-level audio capture to high-level UI
- **6 layers**: ui, service, connector, worker, data, platform
- **2633 files**: Covering Rust crates, TypeScript/React components, and Tauri plugins

## Contributing

This is early-stage software. The MVP works, but there's much to build. See the technical plan for architecture decisions and next steps.

## License

MIT
