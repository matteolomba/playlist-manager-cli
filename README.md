# Playlist Manager CLI

Terminal application to manage Spotify playlists with AI-powered sorting.

## Documentation

- **User Guide**: [docs/user/README.md](docs/user/README.md)
- **CLI Usage**: [docs/user/CLI_USAGE.md](docs/user/CLI_USAGE.md)
- **Changelog**: [docs/user/CHANGELOG.md](docs/user/CHANGELOG.md)
- **Developer**: [docs/dev/ARCHITECTURE.md](docs/dev/ARCHITECTURE.md)

## OpenSpec Specifications

Technical specifications in [specs/](specs/) directory:

- `project.openspec.yaml` - Overall project specification
- `gemini-client.openspec.yaml` - Gemini AI client component
- `oauth2-flow.openspec.yaml` - OAuth2 authentication flow
- `cli-interface.openspec.yaml` - CLI and TUI interface
- `backup-restore.openspec.yaml` - Backup and restore subsystem

## Quick Start

```bash
# Clone and setup
git clone <repository>
cp .env.example .env
# Edit .env with your credentials

# Build
go build -o playlist-manager .

# Run (interactive menu)
./playlist-manager

# Or use CLI commands
./playlist-manager backup
./playlist-manager ai sort <playlist_id>
```

## Project Structure

```
.
├── cmd/              # CLI command handlers
├── internal/         # Internal packages (spotify, gemini, config)
├── pkg/              # Reusable packages
├── data/             # Runtime data (auth, backups, logs)
├── docs/             # Documentation (user & developer)
├── specs/            # OpenSpec technical specifications
├── scripts/          # Utility scripts
├── examples/         # Example configuration files
├── .vscode/          # VS Code settings
├── main.go           # Application entrypoint
├── go.mod
├── go.sum
├── LICENSE
├── .env.example
└── README.md         # This file
```

## License

MIT - See [LICENSE](LICENSE) file.
