package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"playlist-manager/internal/spotify"

	log "playlist-manager/pkg/logger"

	api "github.com/zmb3/spotify/v2"
)

// HandleRestorePlaylist ripristina una playlist da un file di backup
func HandleRestorePlaylist(backupFileName string) error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	userID, err := spotify.GetUserID()
	if err != nil {
		return fmt.Errorf("recupero ID utente fallito: %w", err)
	}

	backupFilePath, err := resolveBackupPath(backupFileName, userID)
	if err != nil {
		return err
	}

	playlist, err := loadBackupPlaylist(backupFilePath)
	if err != nil {
		return err
	}

	destinationPlaylists, err := spotify.GetPlaylists()
	if err != nil {
		return fmt.Errorf("recupero playlist disponibili fallito: %w", err)
	}

	if len(destinationPlaylists) == 0 {
		return fmt.Errorf("nessuna playlist disponibile per il ripristino")
	}

	destinationPlaylist, err := selectDestinationPlaylist(playlist.Name, playlist.TrackIDs, destinationPlaylists)
	if err != nil {
		return err
	}

	if destinationPlaylist == nil {
		fmt.Println("❌ Operazione annullata")
		log.Info("restore_annullato_utente", "playlist_sorgente", playlist.Name)
		return nil
	}

	return executeRestore(playlist, destinationPlaylist)
}

// resolveBackupPath cerca il file di backup nel percorso specificato o nella struttura data/backup
func resolveBackupPath(backupFileName, userID string) (string, error) {
	if _, err := os.Stat(backupFileName); err == nil {
		return backupFileName, nil
	}

	possiblePaths := []string{
		fmt.Sprintf("data/backup/%s/%s", userID, backupFileName),
		fmt.Sprintf("data/backup/%s/altre/%s", userID, backupFileName),
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("file di backup '%s' non trovato", backupFileName)
}

// loadBackupPlaylist carica e parsa il file di backup JSON
func loadBackupPlaylist(backupFilePath string) (*spotify.Playlist, error) {
	data, err := os.ReadFile(backupFilePath)
	if err != nil {
		log.Error("lettura_file_backup_fallita", "errore", err, "percorso", backupFilePath)
		return nil, fmt.Errorf("lettura file di backup fallita: %w", err)
	}

	var playlist spotify.Playlist
	if err := json.Unmarshal(data, &playlist); err != nil {
		log.Error("parsing_backup_fallito", "errore", err, "percorso", backupFilePath)
		return nil, fmt.Errorf("parsing file di backup fallito: %w", err)
	}

	log.Info("backup_caricato", "playlist", playlist.Name, "brani", len(playlist.TrackIDs))
	return &playlist, nil
}

// selectDestinationPlaylist mostra le playlist disponibili e permette la selezione
func selectDestinationPlaylist(sourcePlaylistName string, trackIDs []api.ID, destinationPlaylists []api.SimplePlaylist) (*api.SimplePlaylist, error) {
	fmt.Printf("\n🔄 Ripristino di '%s' (%d brani)\n", sourcePlaylistName, len(trackIDs))
	fmt.Println("Playlist di destinazione disponibili:")
	fmt.Println("=====================================")

	for index, playlist := range destinationPlaylists {
		fmt.Printf("%d. %s (ID: %s)\n", index+1, playlist.Name, playlist.ID)
	}
	fmt.Println("🔙 0. Annulla")

	fmt.Print("\n📥 Inserisci il numero della playlist di destinazione: ")

	var selection int
	if _, err := fmt.Scan(&selection); err != nil {
		log.Error("lettura_input_fallita", "errore", err)
		return nil, fmt.Errorf("lettura input fallita: %w", err)
	}

	if selection == 0 {
		return nil, nil
	}

	if selection < 1 || selection > len(destinationPlaylists) {
		return nil, fmt.Errorf("selezione non valida: %d", selection)
	}

	return &destinationPlaylists[selection-1], nil
}

// executeRestore esegue il ripristino dei brani nella playlist di destinazione
func executeRestore(sourcePlaylist *spotify.Playlist, destinationPlaylist *api.SimplePlaylist) error {
	fmt.Printf("\n⏳ Ripristino di '%s' in '%s' in corso...\n", sourcePlaylist.Name, destinationPlaylist.Name)
	log.Info("restore_iniziato",
		"sorgente", sourcePlaylist.Name,
		"destinazione", destinationPlaylist.Name,
		"brani", len(sourcePlaylist.TrackIDs),
	)

	if err := spotify.AddTracksToPlaylist(sourcePlaylist.TrackIDs, destinationPlaylist.ID); err != nil {
		log.Error("restore_fallito", "errore", err, "destinazione", destinationPlaylist.Name)
		return fmt.Errorf("ripristino fallito: %w", err)
	}

	fmt.Printf("✅ Ripristino completato! %d brani aggiunti a '%s'\n", len(sourcePlaylist.TrackIDs), destinationPlaylist.Name)
	log.Info("restore_completato",
		"destinazione", destinationPlaylist.Name,
		"brani_aggiunti", len(sourcePlaylist.TrackIDs),
	)

	return nil
}
