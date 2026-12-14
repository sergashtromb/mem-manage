# windisk — full documentation

CLI utility for analyzing disk space usage and managing applications on Windows.

## Table of Contents

- [Installation](#installation)
- [Commands](#commands)
  - [apps](#apps)
  - [folders](#folders)
  - [explore](#explore)
  - [install](#install)
- [Features](#features)
- [Project Structure](#project-structure)

---

## Installation

### From source

```bash
go build -o windisk.exe ./main.go
```

### Automatic installation

```bash
windisk install
```

Copies the binary to `%LOCALAPPDATA%\Programs\windisk` and adds that directory to the user's PATH via the Windows Registry (`HKCU\Environment`). Changes to PATH take effect after restarting the terminal.

---

## Commands

### apps

Scans the Windows Registry and lists installed applications with names, versions, publishers, install locations, and sizes.

**Syntax:**

```
windisk apps [flags]
```

**Flags:**

| Flag | Short | Default | Description |
|---|---|---|---|
| `--all` | `-a` | `false` | Include system components in the scan |
| `--top` | `-t` | `50` | Show only the top N apps by size |
| `--min-size` | `-m` | `""` | Minimum size filter (e.g. `100MB`, `1.5GB`, `500KB`) |

**Examples:**

```bash
# Show top 50 installed applications
windisk apps

# Include system components
windisk apps --all

# Only apps larger than 500 MB
windisk apps --min-size 500MB

# Show top 100 applications
windisk apps --top 100

# Combined flags
windisk apps --all --top 20 --min-size 100MB
```

**Size format:**

Supported suffixes: `KB`, `MB`, `GB`. Values without a suffix are interpreted as bytes.

---

### folders

Traverses a directory tree, calculates the size and file count of every subfolder, and renders a sorted table with visual bar and pie charts.

**Syntax:**

```
windisk folders [path] [flags]
```

**Arguments:**

| Argument | Default | Description |
|---|---|---|
| `path` | `.` | Directory to analyze |

**Flags:**

| Flag | Short | Default | Description |
|---|---|---|---|
| `--top` | `-n` | `10` | Show only the top N folders |

**Examples:**

```bash
# Analyze the current directory
windisk folders

# Analyze a specific directory
windisk folders C:\Users

# Show only the top 5 folders
windisk folders --top 5

# Combined options
windisk folders C:\ProgramFiles -n 20
```

**Visualization:**

Results are displayed in three formats:
1. **Table** — all found folders with sizes and file counts
2. **Bar chart** — top 10 folders by size
3. **Pie chart** — disk usage distribution

**Size color coding:**

| Color | Size |
|---|---|
| 🟢 Green | < 100 MB |
| 🟡 Yellow | 100 MB — 1 GB |
| 🔴 Red | > 1 GB |

---

### explore

Launches an interactive full-screen terminal file explorer with arrow-key navigation, visual size bars, and sorting options.

**Syntax:**

```
windisk explore [path]
```

**Arguments:**

| Argument | Default | Description |
|---|---|---|
| `path` | `.` | Starting directory |

**Examples:**

```bash
# Open the file explorer in the current directory
windisk explore

# Start from a specific directory
windisk explore C:\Users
```

**Controls (inside the explorer):**

| Keys | Action |
|---|---|
| `↑` / `k` | Navigate up |
| `↓` / `j` | Navigate down |
| `Enter` | Open (enter) the selected directory |
| `Backspace` / `←` | Go up one level |
| `S` | Toggle sort mode (Name / Size / Time) |
| `PgUp` / `U` | Page up |
| `PgDn` / `D` | Page down |
| `Ctrl+C` / `Q` / `Esc` | Quit |

---

### install

Installs `windisk` into the system by adding it to the user's PATH.

**Syntax:**

```
windisk install
```

**Flags:**

None.

**Description:**

The command performs the following actions:
1. Copies the current binary to `%LOCALAPPDATA%\Programs\windisk`
2. Adds that directory to the user's PATH variable via the Windows Registry (`HKCU\Environment`)

> **Note:** You must restart the terminal or session for PATH changes to take effect.

---

## Features

### Cross-platform build tags

The project uses Go build tags (`//go:build windows` and `//go:build !windows`) for the `registry` and `install` packages. This allows compiling the project on non-Windows platforms with graceful error handling for Windows-dependent features.

### Auto TTY detection

The UI layer automatically disables colors and PTerm graphics when stdout is not a terminal (e.g., when piping to a file). The `--no-color` flag allows manual override.

### Parallel scanning

The `folders` command uses up to 16 concurrent goroutines (semaphore-bounded) to calculate folder sizes, significantly speeding up analysis of large directory trees.

### Symlink protection

Both `folders` and `explore` skip symlinks to avoid infinite loops when symbolic links point to parent directories.

### Permission error resilience

Permission-denied errors during directory walks are logged as warnings and skipped; the scan continues.

### Application deduplication

The `apps` command deduplicates results by display name (case-insensitive) when scanning multiple registry paths.

### Registry size conversion

The `EstimatedSize` value in the Windows Registry is stored in KB and is automatically converted to bytes.

---

## Project Structure

```
windisk/
├── main.go                      # Entry point: calls cmd.Execute()
├── go.mod                       # Module: windisk, Go 1.26.0
├── go.sum                       # Dependency checksums
├── README.md                    # Quick overview and links
│
├── cmd/                         # CLI command definitions (Cobra)
│   ├── root.go                  # Root command, global flags, Execute()
│   ├── apps.go                  # "apps" subcommand + parseSize() helper
│   ├── folders.go               # "folders" subcommand
│   ├── explore.go               # "explore" subcommand (Bubble Tea TUI)
│   └── install.go               # "install" subcommand
│
├── internal/                    # Internal packages (not importable externally)
│   ├── ui/ui.go                 # Terminal output: tables, charts, colors, TTY
│   ├── disk/disk.go             # Filesystem traversal and parallel size calculation
│   ├── disk/disk_test.go        # Unit tests for disk
│   ├── explore/explore.go       # Interactive file explorer (Bubble Tea)
│   ├── registry/registry.go     # Windows Registry access (//go:build windows)
│   ├── registry/registry_stub.go# Non-Windows stub (//go:build !windows)
│   ├── registry/registry_test.go# Unit tests for registry
│   ├── install/install.go       # Self-install logic (//go:build windows)
│   └── install/install_stub.go  # Non-Windows stub (//go:build !windows)
│
├── .github/workflows/build.yml  # CI: test + cross-compile + releases
└── docs/
    ├── en.md                    # Full documentation in English
    └── ru.md                    # Полная документация на русском
```

### Architecture

The project follows a clean **layered architecture**:

1. **`main.go`** — thin entry point calling `cmd.Execute()`
2. **`cmd/`** — Cobra command definitions. Each subcommand declares a `*cobra.Command`, configures flags in `init()`, and defines a `Run` callback. Commands delegate actual work to `internal/` packages
3. **`internal/`** — business logic, completely independent of Cobra/CLI:
   - **`ui`** — presentation layer (PTerm tables, charts, color coding, TTY detection)
   - **`disk`** — filesystem traversal and parallel size calculation
   - **`explore`** — Bubble Tea TUI model for the interactive file explorer
   - **`registry`** — Windows Registry API access for installed applications
   - **`install`** — self-install logic to user PATH

### Key dependencies

| Package | Purpose |
|---|---|
| `github.com/spf13/cobra` | CLI framework |
| `github.com/charmbracelet/bubbletea` | TUI framework (file explorer) |
| `github.com/charmbracelet/bubbles` | UI components for Bubble Tea |
| `github.com/charmbracelet/lipgloss` | Terminal UI styling |
| `github.com/pterm/pterm` | Terminal output (tables, charts, colors) |
| `golang.org/x/sys/windows/registry` | Windows Registry access |
