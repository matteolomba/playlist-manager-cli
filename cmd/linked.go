package cmd

import (
	"encoding/json"
	"fmt"
	"playlist-manager/internal/spotify"
	"playlist-manager/pkg/terminal"
)

// HandleLinkedList mostra le playlist collegate configurate
func HandleLinkedList() error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	playlists, err := terminal.LoadLinkedPlaylists()
	if err != nil {
		return fmt.Errorf("errore nel caricamento delle playlist collegate: %w", err)
	}

	if len(playlists) == 0 {
		fmt.Println("Nessuna playlist collegata configurata.")
		fmt.Println("Usa il menu interattivo per crearne una.")
		return nil
	}

	fmt.Println("Playlist collegate configurate:")
	fmt.Println("================================")
	for i, p := range playlists {
		fmt.Printf("%d. %s (ID: %s)\n", i+1, p.Name, p.ID)
		fmt.Printf("   Origine: %d playlist\n", len(p.Origin))
		fmt.Printf("   Destinazione: %d playlist\n", len(p.Destination))
	}

	return nil
}

// HandleLinkedMenu apre il menu interattivo per la gestione delle playlist collegate
func HandleLinkedMenu() error {
	return terminal.LinkedMenu()
}

// LinkedSyncOptions holds options for the linked sync command
type LinkedSyncOptions struct {
	DryRun     bool
	JSONOutput bool
	AddOnly    bool
	RemoveOnly bool
}

// HandleLinkedSync sincronizza una playlist collegata
func HandleLinkedSync(playlistID string, opts LinkedSyncOptions) error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	playlist, err := terminal.FindLinkedPlaylistByID(playlistID)
	if err != nil {
		return err
	}

	fmt.Printf("🔄 Sincronizzazione playlist collegata: %s\n", playlist.Name)
	fmt.Printf("   Origine: %d playlist\n", len(playlist.Origin))
	fmt.Printf("   Destinazione: %d playlist\n", len(playlist.Destination))

	addSongs := !opts.RemoveOnly
	removeSongs := !opts.AddOnly

	if opts.DryRun {
		fmt.Println("\n🔍 Dry run: nessuna modifica verrà apportata.")
		// In dry run mode, we just show what would be synced
		fmt.Println("   Per eseguire la sincronizzazione, rimuovi il flag --dry-run.")
		return nil
	}

	if err := terminal.SyncLinkedPlaylist(*playlist, addSongs, removeSongs); err != nil {
		return fmt.Errorf("errore nella sincronizzazione: %w", err)
	}

	fmt.Println("\n✅ Sincronizzazione completata!")
	return nil
}

// HandleLinkedShow mostra i dettagli di una playlist collegata
func HandleLinkedShow(playlistID string, jsonOutput bool) error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	playlist, err := terminal.FindLinkedPlaylistByID(playlistID)
	if err != nil {
		return err
	}

	if jsonOutput {
		data, err := json.MarshalIndent(playlist, "", "  ")
		if err != nil {
			return fmt.Errorf("errore nel serializzare la playlist: %w", err)
		}
		fmt.Println(string(data))
		return nil
	}

	fmt.Printf("🔗 Playlist collegata: %s\n", playlist.Name)
	fmt.Printf("   ID: %s\n", playlist.ID)
	fmt.Println("\n   📥 Origine:")
	for _, p := range playlist.Origin {
		fmt.Printf("      - %s (ID: %s)\n", p.Name, p.ID)
	}
	fmt.Println("\n   🎯 Destinazione:")
	for _, p := range playlist.Destination {
		fmt.Printf("      - %s (ID: %s)\n", p.Name, p.ID)
	}

	return nil
}
