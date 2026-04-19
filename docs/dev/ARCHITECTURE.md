# Struttura del Progetto Playlist Manager

## 📁 Organizzazione Directory

```
```
playlist-manager-cli/
├── main.go                          # Entry point del programma (puro routing)
├── cmd/                             # Comandi CLI
│   ├── cli.go                       # [NUOVO] Routing e handler CLI (HandleCLI, HandleAICommand, etc.)
│   ├── ai.go                        # Handler comandi AI (HandleAIList, HandleAIAdd, etc.)
│   ├── linked.go                    # Handler comandi linked playlists
│   └── general.go                   # Handler comandi generali (list, tracks)
```
├── internal/                        # Logica interna (privata al package)
│   ├── config/
│   │   └── env.go                   # Configurazione da variabili d'ambiente
│   ├── spotify/
│   │   └── spotify.go               # Integrazione API Spotify
│   └── gemini/                      # [NUOVO] API Google Gemini per AI
│       ├── client.go                # Inizializzazione e gestione client
│       └── sort.go                  # Funzioni di sorting intelligente
├── pkg/                             # Pacchetti pubblici riutilizzabili
│   ├── logger/
│   │   └── logger.go                # Sistema di logging
│   ├── terminal/                    # Interfaccia interattiva
│   │   ├── terminal.go              # Menu principale
│   │   ├── ai.go                    # [CONSOLIDATO] Menu AI + logica + config
│   │   ├── linked.go                # Menu e logica linked playlists
│   │   └── [RIMOSSI] ai_config.go, ai_menu.go
│   ├── utils/
│   │   └── utils.go                 # Funzioni utility
│   └── version/
│       └── version.go               # Versione del programma
├── data/                            # Dati persistenti
│   ├── auth/                        # Autenticazione Spotify
│   ├── backup/                      # Backup playlist
│   ├── playlists/                   # Configurazione playlist collegate
│   └── ai_config.json               # Configurazione AI
└── go.mod                           # Dipendenze Go
```

## 🔄 Flusso Architetturale

### Menu Interattivo
```
main() → Display() (terminal.go) → Menù Principale
                   ├── Opzione 6: Linked Playlists
                   │           └── LinkedMenu() (linked.go)
                   ├── Opzione 8: Gestisci AI
                   │           └── AIMenu() (ai.go)
                   └── Altre operazioni
```

### Comandi CLI Generali
```
main() → handleCLI() → Routing comandi
                      ├── list → cmd.HandleListPlaylists()
                      ├── tracks <id> → cmd.HandlePlaylistTracks()
                      ├── backup [<id>] → cmd.HandleBackupPlaylist() [IMPLEMENTATO]
                      │                 └── All playlists se senza <id> (HandleBackupAllPlaylists)
                      ├── restore <file> → cmd.HandleRestorePlaylist() [IMPLEMENTATO]
                      ├── ai <subcommand> → handleAICommand()
                      └── linked <subcommand> → handleLinkedCommand()
```

### Comandi CLI AI
```
handleAICommand(args) → Routing AI
                      ├── list → cmd.HandleAIList()
                      ├── playlists → cmd.HandleAIPlaylists()
                      ├── add <id> <desc> → cmd.HandleAIAdd()
                      ├── remove <id> → cmd.HandleAIRemove()
                      ├── update <id> <desc> → cmd.HandleAIUpdate()
                      └── sort <id> → cmd.HandleAISort()
```

### Comandi CLI Linked
```
handleLinkedCommand(args) → Routing Linked
                          ├── list → cmd.HandleLinkedList()
                          └── menu → cmd.HandleLinkedMenu()
```

### AI Sorting Architecture
```
cmd.HandleAISort(sourcePlaylistID)
          ↓
terminal.AISortPlaylist()
          ↓
gemini.Init()        - Inizializza client Gemini
gemini.AnalyzeTrack() - Analizza ogni traccia
          ↓
Gemini API
  └─ gemini-1.5-flash model
```

## 📦 Separazione delle Responsabilità

### cmd/ - Handler CLI
**Responsabilità**: Gestire i comandi CLI da linea di comando
- **File**: `cli.go` (routing), `ai.go`, `linked.go`, `general.go` (handler specifici)
- **Esportati**: Funzioni `Handle*` (maiuscole) e funzioni di printing
- **Dipendenze**: `internal/spotify`, `pkg/terminal`, `pkg/version`
- **Uso**: Automazione, script, CI/CD
- **Implementazioni Completate (v0.5.0)**:
  - `HandleListPlaylists()` - Elenca playlist
  - `HandlePlaylistTracks()` - Mostra tracce playlist
  - `HandleBackupPlaylist(id)` - Backup singola playlist [NUOVO]
  - `HandleBackupAllPlaylists()` - Backup tutte playlist personali [NUOVO]
  - `HandleRestorePlaylist(file)` - Ripristino da backup file [NUOVO]
  - `HandleAI*()` - Comandi AI
  - `HandleLinked*()` - Comandi linked playlists
- **Esempio**: `playlist-manager backup` o `playlist-manager restore data/backup/user/2024-01-15/123abc.json`

### pkg/terminal/ - Menu Interattivo
**Responsabilità**: Interfaccia utente menu-driven
- **File**: `terminal.go` (main menu), `ai.go` (AI menu), `linked.go` (linked menu)
- **Esportati**: Funzioni `Display()`, `AIMenu()`, `LinkedMenu()`
- **Dipendenze**: `internal/spotify`, `internal/gemini`, `pkg/utils`
- **Uso**: Menu interattivo
- **Esempio**: Opzione 8 nel menu principale

### pkg/terminal/ai.go - Consolidato
**Responsabilità**: Menu AI + gestione configurazione + logica smistamento
- **Strutture**: `AIPlaylist`, `AIConfig`
- **Funzioni**: 
  - `AIMenu()` - Menu interattivo (prima: `AIMenu()`)
  - `LoadAIConfig()`, `SaveAIConfig()` - I/O configurazione
  - `AISortPlaylist()` - Sorting via CLI
  - `showAIPlaylists()`, `addAIPlaylistMenu()`, etc. - Operazioni menu
- **Integrazione gemini**: Usa `gemini.AnalyzeTrack()` per sorting

### internal/gemini/ - API Gemini
**Responsabilità**: Gestione connessione e AI analysis
- **File**: `client.go` (manager client), `sort.go` (logica AI)
- **Esportati**: 
  - `Init(apiKey)` - Inizializza client
  - `GenerateContent()` - Genera contenuto Gemini
  - `AnalyzeTrack()` - Analizza traccia per sorting
  - Strutture: `TrackInfo`, `AIPlaylist`
- **Dipendenze**: `google.com/generative-ai-go`
- **Uso**: Tutti i comandi che richiedono AI (CLI e menu)

### internal/spotify/ - API Spotify
**Responsabilità**: Integrazione API Spotify
- **Funzioni pubbliche**: `Init()`, `Auth()`, `GetPlaylists()`, `GetTracks()`, etc.
- **Dipendenze**: `github.com/zmb3/spotify/v2`
- **Uso**: Accesso ai dati Spotify

### internal/config/ - Configurazione
**Responsabilità**: Caricamento variabili d'ambiente
- **Esportati**: `Envs` (variabili globali)
- **Uso**: `Envs.GeminiAPIKey`, `Envs.LogLevel`

### pkg/version/ - Versioning
**Responsabilità**: Versione unica del programma
- **Esportati**: `const Version = "0.5.0"`
- **Uso**: Help, menu principale

## 🎯 Principi di Organizzazione

1. **Separazione Menu/CLI**: 
   - Menu interattivo in `pkg/terminal/`
   - Comandi CLI in `cmd/`
   - Routing in `main.go`

2. **Uno File per Grande Operazione**:
   - `pkg/terminal/ai.go` - Tutte operazioni AI (menu + config + sorting)
   - `pkg/terminal/linked.go` - Tutte operazioni linked playlists
   - `cmd/ai.go` - Tutti handler CLI AI
   - `cmd/linked.go` - Tutti handler CLI linked
   - `cmd/general.go` - Handler generali

3. **Gemini Package Separato**:
   - Logica AI isolata in `internal/gemini/`
   - Usabile da menu e CLI
   - Facile da testare/mockare

4. **Unica Fonte di Verità**:
   - Versione in `pkg/version/version.Version`
   - Config in `internal/config/env.go`

5. **Dipendenze Esplicite**:
   - `cmd/` → `pkg/terminal`, `internal/spotify`
   - `pkg/terminal/ai.go` → `internal/gemini`, `internal/spotify`
   - `main.go` → `cmd`, `pkg/terminal`, `pkg/version`

## 🚀 Come Aggiungere Nuove Funzionalità

### Aggiungere un Nuovo Comando CLI
1. Aggiungere handler in file specifico `cmd/*.go` (es: `cmd/search.go` per `search` comando, funzione `HandleSearch*`)
2. Aggiungere case in `cmd/cli.go` `HandleCLI()` per routing
3. Aggiornare help in `cmd/cli.go` `PrintUsage()`

**Esempio: Nuovo comando `playlist-manager search <query>`**
```go
// cmd/search.go
func HandleSearch(query string) error { ... }

// cmd/cli.go - HandleCLI()
case "search":
    if len(args) < 2 { ... }
    return HandleSearch(args[1])
```

### Aggiungere un Menu Interattivo
1. Creare file separato in `pkg/terminal/` (es: `pkg/terminal/search.go`)
2. Aggiungere funzione `SearchMenu()` esportata
3. Richiamare da `terminal.go` nel case appropriato

### Aggiungere AI Analysis per Nuova Funzionalità
1. Aggiungere metodo in `internal/gemini/sort.go`
2. Usare `GenerateContent()` o creare metodo specializzato
3. Importare in `pkg/terminal/ai.go` o dove necessario

### Aggiungere Nuova Configurazione
1. Aggiungere struct nel file `.go` appropriato (es: `AIConfig` in `pkg/terminal/ai.go`)
2. Aggiungere funzioni `Load*()` e `Save*()` con file JSON
3. Esportare funzioni pubbliche per accesso CLI

## 📊 File Count & Organization

**Total Go Files**: 16 (era 15, aggiunto cli.go)
- **cmd/**: 4 file (cli.go per routing, ai.go, linked.go, general.go per handler)
- **internal/**: 3 subdirs (config, spotify, gemini)
- **pkg/**: 5 subdirs (logger, terminal, utils, version)
- **Root**: 1 (main.go - ora pulito, solo routing)

**Lines of Code Estimate**:
- `cmd/cli.go`: 160 lines (routing)
- `cmd/ai.go`: 206 lines (AI handlers)
- `cmd/general.go`: 291 lines (list, tracks, backup, restore) [EXPANDED v0.5.0]
- `cmd/linked.go`: 19 lines (linked handlers)
- `main.go`: 36 lines (entry point)
- `internal/gemini/`: ~100 lines
- `internal/spotify/`: ~500 lines
- `pkg/terminal/ai.go`: ~700 lines (consolidato)
- `pkg/terminal/linked.go`: ~700 lines
- `pkg/terminal/terminal.go`: ~620 lines
- **Total**: ~3730+ lines

