# homelab-tui

A feature-rich TUI for managing Docker containers, built with Go and the Charm stack.

## Installation

```bash
# Clone the repository
git clone https://github.com/mikul1999-pixel/homelab-tui.git
cd homelab-tui

# Initialize go modules
go mod download

# Build the binary
make build

# Run it
make run
```

## Usage

### Navigation

- **Tab** or **1-4**: Switch between views (Containers, Details, Logs, Snapshots)
- **up/down** or **j/k**: Navigate through lists
- **Enter**: Select item
- **q**: Quit application
- **r**: Refresh current view

### Container Operations

When viewing containers or details:

- **s**: Start container
- **x**: Stop container
- **t**: Restart container
- **u**: Update container
- **c**: Create snapshot

### Log Viewer

- **g**: Go to top of logs
- **G**: Go to bottom of logs
- **up/down**: Scroll through logs

### Snapshots

- **d**: Delete selected snapshot
- **Enter**: View snapshot details
