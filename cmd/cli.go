package cmd

import (
	"fmt"
	"playlist-manager/pkg/version"
	"strconv"
)

// HandleCLI gestisce i comandi da linea di comando
func HandleCLI(args []string) error {
	if len(args) == 0 {
		PrintUsage()
		return nil
	}

	command := args[0]

	switch command {
	case "--version", "-v":
		fmt.Printf("playlist-manager v%s\n", version.Version)
		return nil
	case "ai":
		return HandleAICommand(args[1:])
	case "linked":
		return HandleLinkedCommand(args[1:])
	case "list":
		return HandleListPlaylists()
	case "tracks":
		if len(args) < 2 {
			fmt.Println("Uso: playlist-manager tracks <playlist_id>")
			return fmt.Errorf("parametro playlist_id mancante")
		}
		return HandlePlaylistTracks(args[1])
	case "backup":
		if len(args) == 2 {
			return HandleBackupPlaylist(args[1], "backup")
		} else if len(args) > 2 {
			return HandleBackupPlaylist(args[1], args[2])
		} else {
			return HandleBackupAllPlaylists()
		}
	case "restore":
		if len(args) < 2 {
			fmt.Println("Uso: playlist-manager restore <backup_file>")
			return fmt.Errorf("parametro backup_file mancante")
		}
		return HandleRestorePlaylist(args[1])
	case "orphans":
		opts := OrphanOptions{DryRun: true}
		for i := 1; i < len(args); i++ {
			switch args[i] {
			case "--create":
				opts.Create = true
				opts.DryRun = false
			case "--dry-run":
				opts.DryRun = true
			case "--json":
				opts.JSONOutput = true
			case "--exclude":
				if i+1 < len(args) {
					opts.ExcludeIDs = append(opts.ExcludeIDs, args[i+1])
					i++
				}
			}
		}
		return HandleOrphans(opts)
	case "help", "-h", "--help":
		PrintUsage()
		return nil
	default:
		fmt.Printf("Comando sconosciuto: %s\n\n", command)
		PrintUsage()
		return fmt.Errorf("comando sconosciuto: %s", command)
	}
}

// HandleAICommand gestisce i sottocomandi AI
func HandleAICommand(args []string) error {
	if len(args) == 0 {
		PrintAIUsage()
		return nil
	}

	subcommand := args[0]

	switch subcommand {
	case "list":
		return HandleAIList()
	case "playlists":
		return HandleAIPlaylists()
	case "add":
		if len(args) < 3 {
			fmt.Println("Uso: playlist-manager ai add <playlist_id> <description>")
			return fmt.Errorf("parametri insufficienti per il comando add")
		}
		return HandleAIAdd(args[1], args[2])
	case "remove":
		if len(args) < 2 {
			fmt.Println("Uso: playlist-manager ai remove <playlist_id>")
			return fmt.Errorf("parametro playlist_id mancante")
		}
		return HandleAIRemove(args[1])
	case "update":
		if len(args) < 3 {
			fmt.Println("Uso: playlist-manager ai update <playlist_id> <description>")
			return fmt.Errorf("parametri insufficienti per il comando update")
		}
		return HandleAIUpdate(args[1], args[2])
	case "sort":
		if len(args) < 2 {
			fmt.Println("Uso: playlist-manager ai sort <source_playlist_id> [--yes]")
			return fmt.Errorf("parametro source_playlist_id mancante")
		}
		skipConfirm := false
		for i := 2; i < len(args); i++ {
			if args[i] == "--yes" || args[i] == "-y" {
				skipConfirm = true
			}
		}
		return HandleAISort(args[1], skipConfirm)
	case "suggest":
		if len(args) < 2 {
			fmt.Println("Uso: playlist-manager ai suggest <playlist_id> [--count N] [--json] [--interactive]")
			return fmt.Errorf("parametro playlist_id mancante")
		}
		opts := SuggestOptions{Count: 5, Interactive: true}
		for i := 2; i < len(args); i++ {
			switch args[i] {
			case "--count":
				if i+1 < len(args) {
					n, err := strconv.Atoi(args[i+1])
					if err == nil && n > 0 {
						opts.Count = n
					}
					i++
				}
			case "--json":
				opts.JSONOutput = true
				opts.Interactive = false
			case "--interactive":
				opts.Interactive = true
			}
		}
		return HandleAISuggest(args[1], opts)
	default:
		fmt.Printf("Sottocomando AI sconosciuto: %s\n\n", subcommand)
		PrintAIUsage()
		return fmt.Errorf("sottocomando AI sconosciuto: %s", subcommand)
	}
}

// HandleLinkedCommand gestisce i sottocomandi linked
func HandleLinkedCommand(args []string) error {
	if len(args) == 0 {
		PrintLinkedUsage()
		return nil
	}

	subcommand := args[0]

	switch subcommand {
	case "list":
		return HandleLinkedList()
	case "menu":
		return HandleLinkedMenu()
	case "sync":
		if len(args) < 2 {
			fmt.Println("Uso: playlist-manager linked sync <playlist_id> [--dry-run] [--json] [--add-only] [--remove-only]")
			return fmt.Errorf("parametro playlist_id mancante")
		}
		opts := LinkedSyncOptions{}
		for i := 2; i < len(args); i++ {
			switch args[i] {
			case "--dry-run":
				opts.DryRun = true
			case "--json":
				opts.JSONOutput = true
			case "--add-only":
				opts.AddOnly = true
			case "--remove-only":
				opts.RemoveOnly = true
			}
		}
		return HandleLinkedSync(args[1], opts)
	case "show":
		if len(args) < 2 {
			fmt.Println("Uso: playlist-manager linked show <playlist_id> [--json]")
			return fmt.Errorf("parametro playlist_id mancante")
		}
		jsonOutput := false
		for i := 2; i < len(args); i++ {
			if args[i] == "--json" {
				jsonOutput = true
			}
		}
		return HandleLinkedShow(args[1], jsonOutput)
	default:
		fmt.Printf("Sottocomando linked sconosciuto: %s\n\n", subcommand)
		PrintLinkedUsage()
		return fmt.Errorf("sottocomando linked sconosciuto: %s", subcommand)
	}
}

// PrintUsage mostra l'uso generale del programma
func PrintUsage() {
	fmt.Printf("Playlist Manager CLI v%s\n\n", version.Version)
	fmt.Println("Uso:")
	fmt.Println("  playlist-manager                 Avvia il menu interattivo")
	fmt.Println("  playlist-manager list            Mostra tutte le playlist")
	fmt.Println("  playlist-manager tracks <id>     Mostra brani di una playlist")
	fmt.Println("  playlist-manager backup [<id>]   Salva playlist (tutte se non specificato)")
	fmt.Println("  playlist-manager restore <file>  Ripristina una playlist da backup")
	fmt.Println("  playlist-manager ai <comando>    Gestisci configurazione AI")
	fmt.Println("  playlist-manager linked <cmd>    Gestisci playlist collegate")
	fmt.Println("  playlist-manager help            Mostra questo aiuto")
	fmt.Println()
	fmt.Println("Esempi:")
	fmt.Println("  playlist-manager list")
	fmt.Println("  playlist-manager backup")
	fmt.Println("  playlist-manager ai list")
	fmt.Println("  playlist-manager ai add 123456789 \"Playlist per rock\"")
	fmt.Println("  playlist-manager ai sort source_playlist_id")
	fmt.Println("  playlist-manager linked list")
	fmt.Println()
	fmt.Println("Usa 'playlist-manager ai -h' o 'playlist-manager linked -h' per più dettagli")
}

// PrintAIUsage mostra l'uso specifico dei comandi AI
func PrintAIUsage() {
	fmt.Println("Comandi AI disponibili:")
	fmt.Println("  list                             Mostra playlist configurate per AI")
	fmt.Println("  playlists                        Mostra playlist Spotify disponibili")
	fmt.Println("  add <id> <desc>                  Aggiungi playlist alla configurazione AI")
	fmt.Println("  remove <id>                      Rimuovi playlist dalla configurazione AI")
	fmt.Println("  update <id> <desc>               Aggiorna descrizione playlist AI")
	fmt.Println("  sort <source_id>                 Smista playlist con AI")
}

// PrintLinkedUsage mostra l'uso specifico dei comandi linked
func PrintLinkedUsage() {
	fmt.Println("Comandi linked disponibili:")
	fmt.Println("  list                             Mostra playlist collegate configurate")
	fmt.Println("  show <id> [--json]               Mostra dettagli di una playlist collegata")
	fmt.Println("  sync <id> [--dry-run] [--json]   Sincronizza una playlist collegata")
	fmt.Println("  menu                             Apri menu interattivo per gestire linked")
}
