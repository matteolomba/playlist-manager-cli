# Playlist Manager CLI

Applicazione Go per gestire playlist Spotify con sorting AI-powered tramite Google Gemini.

## Quick Start

```bash
cp .env.example .env
# Configura: SPOTIFY_ID, SPOTIFY_SECRET, GEMINI_API_KEY
go build -o playlist-manager .
./playlist-manager                    # Menu interattivo
./playlist-manager list               # Lista playlist
./playlist-manager backup             # Backup tutte le playlist
./playlist-manager ai sort <id>       # Sorting AI
```

## Stack

- **Linguaggio**: Go 1.25
- **CLI**: Routing manuale (no cobra/urfave) — switch-case in `cmd/cli.go`
- **HTTP**: Gin (`:8000`) per server OAuth2 callback
- **API**: Spotify Web API (`zmb3/spotify/v2`), Google Gemini AI (`google.golang.org/genai`)
- **Auth**: OAuth2 flow con server Gin locale, CSRF protection (`utrack/gin-csrf`)
- **Config**: Variabili d'ambiente via `.env` (godotenv)
- **Logging**: `log/slog` con JSON handler (`pkg/logger/`)
- **Versione**: 0.5.0 (`pkg/version/version.go`)

## Architettura

```
main.go           → Entry point: config load, log init, spotify init
                    → se args: cmd.HandleCLI() → routing comandi
                    → se no args: terminal.Display() → menu interattivo
cmd/              → Handler CLI (routing + implementazione comandi)
  cli.go          → HandleCLI(), HandleAICommand(), HandleLinkedCommand(), PrintUsage()
  general.go      → HandleListPlaylists(), HandlePlaylistTracks()
  ai.go           → HandleAIList/Playlists/Add/Remove/Update/Sort()
  linked.go       → HandleLinkedList(), HandleLinkedMenu()
  backup.go       → HandleBackupPlaylist(), HandleBackupAllPlaylists()
  restore.go      → HandleRestorePlaylist()
internal/         → Logica privata (no accesso esterno)
  config/env.go   → Caricamento .env, struttura AppConfig, validazione env vars
  spotify/
    spotify.go    → Client Spotify: OAuth2, playlist CRUD, track ops, backup JSON, artist details
  gemini/
    client.go     → Client Gemini: NewClient(), GenerateContent() con retry+backoff, AnalyzeTrack(), cache
pkg/              → Pacchetti riutilizzabili
  terminal/
    types.go      → Tipi dati: AIPlaylist, AIConfig, LinkedPlaylist, TrackDetails
    terminal.go   → Menu principale interattivo
    ai.go         → Menu AI, logica sorting AI, config I/O
    linked.go     → Menu linked playlists, logica sync
  logger/logger.go → Logging strutturato JSON via slog
  utils/utils.go   → RandomString, Capitalize, StringToInt16, ParseLogLevel, ClearTerminal
  version/version.go → const Version = "0.5.0"
data/             → Runtime data (gitignored): auth/, backup/, playlists/
specs/            → OpenSpec technical specifications
docs/             → Documentazione utente e dev
```

## Flusso di Autenticazione OAuth2

1. `spotify.Auth()` avvia un server Gin su `:8000` con CSRF middleware
2. Genera URL di autorizzazione Spotify con state CSRF
3. L'utente autorizza nel browser → callback su `/api/auth`
4. Scambia code per token, salva in `data/auth/token.json`
5. State + session key salvati in `data/auth/auth.yaml`
6. Il server si spegne dopo l'autenticazione

## AI Sorting — Come Funziona

1. Carica configurazione da `data/ai_config.json` (playlist sorgente + destinazione con descrizioni)
2. Recupera tracce dalla playlist sorgente via Spotify API
3. Per ogni traccia, `gemini.AnalyzeTrack()` classifica la traccia contro le playlist destinazione
   - Output JSON strutturato: `{playlist_index, confidence, reasoning, suggested_songs}`
   - Input: artista, generi, album, popolarità, lyrics (se `needs_lyrics: true`)
   - Google Search grounding (se `needs_web_search: true`)
   - Custom prompt (se `custom_prompt` presente)
   - Cache in-memory per evitare di ri-analizzare tracce simili
   - Retry con backoff esponenziale (base 500ms, max 3 tentativi)
4. Sposta le tracce dalla playlist sorgente a quella di destinazione migliore
5. Batch: lettura 50 tracce, scrittura 100 tracce per volta (limiti Spotify API)

## Song Suggestion (AI)

1. Carica playlist configurata e campioni di brani
2. Gemini genera N suggerimenti con titolo, artista, motivo
3. Cerca ogni suggerimento su Spotify
4. Output: tabella o JSON (`--json`)
5. Modalità interattiva: selezione multipla, creazione playlist

## Orphan Songs (NO AI)

1. Recupera tutti i liked songs dell'utente
2. Recupera tutti gli ID di tracce da tutte le playlist
3. Filtra: liked songs non in nessuna playlist
4. Applica esclusioni da config (`excluded_playlist_ids`)
5. Crea la playlist con i brani orfani

## Linked Playlists

Definisce relazioni "collegate" dove le tracce delle playlist origine vengono sincronizzate (aggiunte/rimosse) alle playlist destinazione.

## Comandi CLI

| Comando | Descrizione |
|---------|-------------|
| `--version`, `-v` | Mostra versione |
| `list` | Elenca tutte le playlist |
| `tracks <id>` | Mostra brani di una playlist |
| `backup [<id>]` | Backup singola o tutte le playlist |
| `restore <file>` | Ripristina da file JSON |
| `ai list` | Playlist configurate per AI |
| `ai add <id> <desc>` | Aggiungi playlist AI |
| `ai remove <id>` | Rimuovi playlist AI |
| `ai update <id> <desc>` | Aggiorna descrizione AI |
| `ai sort <id> [--yes]` | Sorting AI di una playlist |
| `ai suggest <id> [--count N] [--json]` | Suggerisci canzoni per playlist |
| `orphans [--create] [--dry-run] [--json] [--exclude <id>]` | Likes non in nessuna playlist |
| `linked list` | Playlist collegate |
| `linked show <id> [--json]` | Mostra dettagli playlist collegata |
| `linked sync <id> [--dry-run] [--json] [--add-only] [--remove-only]` | Sincronizza playlist collegata |
| `linked menu` | Menu interattivo linked |

## Variabili d'Ambiente

| Variabile | Obbligatoria | Descrizione |
|-----------|:---:|-------------|
| `SPOTIFY_ID` | sì | Client ID Spotify (developer.spotify.com) |
| `SPOTIFY_SECRET` | sì | Client Secret Spotify |
| `GEMINI_API_KEY` | sì | API Key Google Gemini |
| `LOG_LEVEL` | no | DEBUG/INFO/WARN/ERROR/FATAL (default: WARN) |

## Convenzioni

- **Lingua**: commenti e log in italiano, codice variabili/funzioni in inglese
- **Errori**: wrapped con `fmt.Errorf("context: %w", err)`
- **Auth**: OAuth2 flow con server Gin locale, token salvato in `data/auth/token.json`
- **AI**: Gemini 1.5 Flash, cache tracce in-memory, retry con backoff esponenziale
- **Backup**: formato JSON (`{id, name, tracks[]}`), salvato in `data/backup/`
- **No unit test**: solo `scripts/test_cli.sh` (smoke test, richiede binary build + auth Spotify)

## Struttura Dati Runtime

```
data/
  auth/
    auth.yaml       → Stato CSRF + auth key
    token.json      → Token OAuth2 Spotify
  backup/           → File JSON backup playlist
  playlists/        → Configurazione linked playlists
  ai_config.json    → Configurazione playlist AI
  log.json          → Log applicativo
```

## Build & Test

```bash
go build -o playlist-manager .       # Build
go vet ./...                         # Static analysis
./scripts/test_cli.sh                # Test base (richiede binary build)
```

## Dipendenze Principali

| Pacchetto | Uso |
|-----------|-----|
| `gin-gonic/gin` | Server HTTP locale per OAuth2 callback |
| `gin-contrib/sessions` | Sessioni per il server OAuth2 |
| `utrack/gin-csrf` | Middleware CSRF per Gin |
| `zmb3/spotify/v2` | Client Spotify Web API |
| `golang.org/x/oauth2` | Client OAuth2 |
| `google.golang.org/genai` | SDK Google Gemini AI |
| `joho/godotenv` | Caricamento variabili da `.env` |
| `savioxavier/termlink` | Hyperlink terminali |
| `gopkg.in/yaml.v3` | Parsing YAML (auth state) |
