# Documentation Index

This directory contains all project documentation, separated by audience.

## User Documentation (`/docs/user`)

- **[README.md](user/README.md)** - Project overview, features, quick start
- **[CLI_USAGE.md](user/CLI_USAGE.md)** - Complete command reference with examples
- **[CHANGELOG.md](user/CHANGELOG.md)** - Release notes and version history

## Developer Documentation (`/docs/dev`)

- **[ARCHITECTURE.md](dev/ARCHITECTURE.md)** - System architecture, component relationships
- **[ai-sorting.md](dev/ai-sorting.md)** - AI sorting feature design

### Kilo Context (`.kilo/`)

Kilo agent definitions and session artifacts are stored in the `.kilo/` directory (see [Project config](https://kilo.ai/docs) for details):
- `.kilo/agent/AGENTS.md` - Agent instructions for this project
- `.kilo/SESSION_SUMMARY.md` - Session history (temporary)
- **[openspec/](../specs/)** - Technical OpenSpec specifications

## OpenSpec Specifications

Technical specifications using the [OpenSpec](https://openspec.dev/) format:

- [`project.openspec.yaml`](../specs/project.openspec.yaml) - System overview, components, decisions
- [`gemini-client.openspec.yaml`](../specs/gemini-client.openspec.yaml) - Gemini AI client API and behavior
- [`oauth2-flow.openspec.yaml`](../specs/oauth2-flow.openspec.yaml) - Spotify OAuth2 authentication
- [`cli-interface.openspec.yaml`](../specs/cli-interface.openspec.yaml) - CLI commands and TUI
- [`backup-restore.openspec.yaml`](../specs/backup-restore.openspec.yaml) - Backup/restore subsystem

Legacy/deprecated specs are in [`specs/legacy/`](../specs/legacy/).
