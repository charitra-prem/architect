# Architect v2: Morphik RAG + Git Hooks

A meta-programming interface for codebase observability powered by Morphik RAG and git hooks.

## Overview

Architect v2 replaces the YAML-based system state tracking with a Morphik RAG-powered approach:

1. **Init**: Index entire codebase into Morphik on first run
2. **Git Hooks**: Auto-update Morphik index on commits/checkouts  
3. **Agent**: Use Morphik retrieval + LiteLLM for codebase analysis
4. **TUI**: Minimal interface with search bar, modes, and query history

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Git Repository                            │
└─────────────────────────────────────────────────────────────────┘
         │                                                │
         ▼                                                ▼
┌─────────────────────┐                   ┌──────────────────────┐
│   Git Hooks         │                   │   architect init     │
│   - post-commit     │                   │   (first-time RAG)   │
│   - post-checkout   │                   └──────────────────────┘
│   - post-merge      │                              │
└─────────────────────┘                              ▼
         │                              ┌──────────────────────────┐
         ▼                              │     Morphik (Hosted)     │
┌─────────────────────┐                 │   ┌─────────────────┐   │
│ architect sync      │ ───────────────▶│   │ Vector Store    │   │
│ (delta updates)     │                 │   │ PostgreSQL      │   │
└─────────────────────┘                 │   │ Embeddings      │   │
                                        │   └─────────────────┘   │
                                        └──────────────────────────┘
                                                     ▲
                                                     │
┌─────────────────────────────────────────────────────────────────┐
│                        architect watch (TUI)                     │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │  Mode: [Diff] [Arch] [Impact] [Custom]      q:quit  r:ref  ││
│  ├─────────────────────────────────────────────────────────────┤│
│  │                                                             ││
│  │  > What changed between main and this branch?               ││
│  │                                                             ││
│  ├─────────────────────────────────────────────────────────────┤│
│  │                                                             ││
│  │  Analysis Results:                                          ││
│  │  ───────────────────                                        ││
│  │  ## Summary                                                 ││
│  │  This branch adds user authentication flow...               ││
│  │                                                             ││
│  │  ## Files Changed (12)                                      ││
│  │  - src/auth/login.ts (+45 -12)                             ││
│  │  - src/api/routes.ts (+23 -8)                              ││
│  │  ...                                                        ││
│  │                                                             ││
│  │  Sources: login.ts:23, routes.ts:45                        ││
│  │                                                             ││
│  └─────────────────────────────────────────────────────────────┘│
│  [↑/↓: history] [tab: mode] [enter: submit] [e: edit prompt]   │
└─────────────────────────────────────────────────────────────────┘
```

## Setup

### 1. Configure Morphik

Set your Morphik URI (get from morphik.ai):

```bash
export MORPHIK_URI="morphik://owner_id:token@api.morphik.ai"
```

### 2. Initialize Architect

```bash
architect init
```

This will:
- Check Morphik connection
- Create a folder for the current branch
- Index all trackable files (respecting .gitignore)
- Install git hooks for auto-sync

### 3. Start Using

```bash
# Launch TUI
architect watch

# Or use CLI
architect query "What is the architecture?"
architect query --mode diff --base main "What changed?"
```

## Commands

### `architect init`
Initialize architect in the current git repository.

Options:
- `--force`: Re-index even if already initialized
- `--skip-hooks`: Don't install git hooks

### `architect watch`
Launch the interactive TUI for codebase analysis.

Key bindings:
- `Tab`: Cycle through modes (Diff → Arch → Impact → Custom)
- `Enter`: Submit query
- `↑/↓`: Navigate history
- `Ctrl+B`: Set base branch (diff mode)
- `Ctrl+T`: Set target branch (diff mode)
- `Q/Esc`: Quit

### `architect query [question]`
Query the codebase from command line.

Options:
- `--mode, -m`: Query mode (diff, arch, impact, custom)
- `--base, -b`: Base branch for diff mode (default: main)
- `--target, -t`: Target branch for diff mode (default: HEAD)
- `--branch`: Branch to query (defaults to current)

Examples:
```bash
# Architecture overview
architect query --mode arch "What is the overall structure?"

# Diff analysis
architect query --mode diff --base main --target feature/auth "What changed?"

# Impact analysis
architect query --mode impact "What depends on src/auth/login.ts?"

# Custom question
architect query "How does error handling work?"
```

### `architect sync`
Synchronize git changes to the Morphik index.

This is called automatically by git hooks, but can be run manually:
```bash
architect sync                    # Sync working directory changes
architect sync --hook post-commit # Called by post-commit hook
```

## Query Modes

### Diff Mode
Analyze changes between git references (branches, commits).

Default prompt: "What are the changes between {base} and {target}?"

### Arch Mode  
Describe the codebase architecture and structure.

Default prompt: "Describe the architecture of this codebase."

### Impact Mode
Analyze what might be affected by changes.

Default prompt: "If I change {files}, what else might be affected?"

### Custom Mode
Free-form question about the codebase.

## Git Hooks

Architect installs these hooks automatically:

- **post-commit**: Index committed changes
- **post-checkout**: Handle branch switches
- **post-merge**: Index merged changes

To manually install hooks:
```bash
# Hooks are installed automatically during init
# To reinstall:
rm -rf .git/hooks/post-commit .git/hooks/post-checkout .git/hooks/post-merge
architect init --force
```

## Per-Branch Isolation

Files are indexed with branch metadata, allowing branch-specific queries:

```go
metadata := map[string]interface{}{
    "file_path": "src/main.go",
    "branch": "feature/auth",  // Current branch
    "language": "go",
}
```

This means:
- Queries are scoped to the current branch by default
- Switching branches updates the available context
- Each branch has its own isolated index

## File Tracking

Architect respects `.gitignore` patterns when indexing:

- Reads `.gitignore` from repo root
- Applies standard patterns (node_modules, .git, etc.)
- Skips binary files and files > 1MB
- Only indexes text files

## History

Query history is stored in `.architect/history.db` (SQLite):

- Automatically saved for each query
- Navigate with ↑/↓ in TUI
- Persisted across sessions

## Configuration

Minimal config stored in `.architect/config.yaml`:

```yaml
morphik_uri: "morphik://..."
branch: "main"
folder: "repo-name:main"
```

## Environment Variables

- `MORPHIK_URI`: Morphik connection URI (required)
  - Format: `morphik://owner_id:token@api.morphik.ai`
  - Or: `http://localhost:8000` for local

## Migration from v1

If you have an existing `.architect/system.yaml` from v1:

1. Back up your old config: `mv .architect .architect.v1`
2. Run `architect init` to create new v2 setup
3. The old YAML-based system is no longer used

## Differences from v1

| Feature | v1 (YAML) | v2 (Morphik) |
|---------|-----------|--------------|
| System definition | Manual YAML | Auto from code |
| Component mapping | File patterns | RAG semantic |
| Flow detection | Static YAML | Dynamic queries |
| Updates | Manual re-init | Git hooks auto-sync |
| Analysis | Local rules | LLM + RAG |
| Branch support | None | Per-branch isolation |

## Troubleshooting

### "MORPHIK_URI not configured"
Set the environment variable:
```bash
export MORPHIK_URI="morphik://your-token@api.morphik.ai"
```

### "Cannot connect to Morphik"
- Check your MORPHIK_URI is correct
- Verify network connectivity
- Check morphik.ai status

### "architect not initialized"
Run `architect init` first to set up indexing.

### Hooks not firing
- Check hooks exist: `ls -la .git/hooks/`
- Verify they're executable: `chmod +x .git/hooks/post-*`
- Check hook content includes architect sync calls

## Development

### Project Structure

```
cmd/architect/
├── main.go       # Entry point
├── init.go       # Initialize command
├── sync.go       # Sync command
├── query.go      # Query command
├── watch.go      # TUI command
└── ...

internal/
├── morphik/      # Morphik API client
│   ├── client.go
│   └── indexer.go
├── search/       # Query agent
│   └── agent.go
├── history/      # SQLite history
│   └── store.go
└── tui/          # Bubbletea TUI
    └── search_tui.go
```

### Building

```bash
go build -o architect ./cmd/architect
```

### Testing

```bash
go test ./...
```

## License

MIT
