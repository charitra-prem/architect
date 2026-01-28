# architect.nvim

Neovim plugin for [Architect](https://github.com/chati/architect) - a meta-programming interface for codebase observability.

## Features

- 🪟 Floating window UI showing system architecture
- ⚡ Real-time updates from file watcher daemon
- 🗺️ Domain-centric view of your codebase
- 📊 Coverage statistics and file distribution
- ⌨️ Vim-style navigation (j/k/q/ESC)

## Installation

### Using [lazy.nvim](https://github.com/folke/lazy.nvim)

```lua
{
  dir = "~/work/architect/nvim/architect.nvim",
  config = function()
    require("architect").setup({
      keymap = "<leader><leader>", -- Default: <leader><leader>
      auto_subscribe = true,
    })
  end,
}
```

### Using [packer.nvim](https://github.com/wbthomason/packer.nvim)

```lua
use {
  "~/work/architect/nvim/architect.nvim",
  config = function()
    require("architect").setup()
  end
}
```

## Prerequisites

1. **Architect daemon must be running:**
   ```bash
   cd your-project/
   architect daemon start
   ```

2. **System definition must exist:**
   ```bash
   architect init      # Creates .architect/system.yaml
   # Edit .architect/system.yaml
   architect index     # Generate index
   ```

## Usage

### Keymaps

Default keymap: `<leader><leader>` (customize in setup)

**In Architect window:**
- `q` or `<Esc>` - Close window
- `j/k` - Navigate up/down
- `r` or `<Ctrl-r>` - Refresh view
- `<Enter>` - Expand/collapse (TODO)

### Commands

- `:Architect` - Open Architect window
- `:ArchitectToggle` - Toggle window
- `:ArchitectClose` - Close window
- `:ArchitectCheck` - Check daemon connection

### API

```lua
local architect = require("architect")

-- Open/close/toggle
architect.open()
architect.close()
architect.toggle()

-- Check daemon
architect.check_daemon()
```

## Configuration

```lua
require("architect").setup({
  -- Keymap to toggle window
  keymap = "<leader><leader>",

  -- Window options
  window = {
    width = 0.8,    -- 80% of screen width
    height = 0.8,   -- 80% of screen height
    border = "rounded",
  },

  -- Auto-subscribe to file changes
  auto_subscribe = true,
})
```

## How It Works

1. Plugin connects to Architect daemon via Unix socket (`.architect/daemon.sock`)
2. Uses JSON-RPC 2.0 protocol to request system state
3. Daemon sends real-time notifications when files change
4. Plugin automatically refreshes view on file changes

## Troubleshooting

**"Daemon not running" error:**
```bash
cd your-project/
architect daemon status
architect daemon start
```

**Plugin not loading:**
- Check that plugin is installed correctly
- Run `:checkhealth` to verify Neovim version (requires 0.7+)

**No updates on file changes:**
- Verify daemon is running: `architect daemon status`
- Check `:ArchitectCheck` for connection status
- Ensure `auto_subscribe = true` in config

## License

MIT
