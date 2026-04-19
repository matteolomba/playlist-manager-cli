package cmd

import (
	"fmt"
	"playlist-manager/internal/spotify"

	log "playlist-manager/pkg/logger"

	api "github.com/zmb3/spotify/v2"
)

func HandleBackupPlaylist(playlistID, commandName string) error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	userID, err := spotify.GetUserID()
	if err != nil {
		return fmt.Errorf("recupero ID utente fallito: %w", err)
	}

	playlist, err := findPlaylistByID(playlistID)
	if err != nil {
		return err
	}

	log.Info("backup_playlist_started",
		"playlist_name", playlist.Name,
		"playlist_id", playlist.ID,
		"user_id", userID,
	)
	fmt.Printf("Salvataggio di '%s' in corso...\n", playlist.Name)

	backupDir, err := spotify.SavePlaylistAsJSON(*playlist, userID)
	if err != nil {
		log.Error("backup_playlist_failed", err,
			"playlist_name", playlist.Name,
		)
		return fmt.Errorf("salvataggio playlist fallito: %w", err)
	}

	log.Info("backup_playlist_completed",
		"playlist_name", playlist.Name,
		"backup_directory", backupDir,
	)
	fmt.Printf("Playlist '%s' salvata in: %s\n", playlist.Name, backupDir)

	return nil
}

func findPlaylistByID(playlistID string) (*api.SimplePlaylist, error) {
	playlists, err := spotify.GetPlaylists()
	if err != nil {
		return nil, fmt.Errorf("recupero playlist fallito: %w", err)
	}

	for index := range playlists {
		if string(playlists[index].ID) == playlistID {
			return &playlists[index], nil
		}
	}

	return nil, fmt.Errorf("playlist con ID '%s' non trovata", playlistID)
}

func HandleBackupAllPlaylists() error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	userID, err := spotify.GetUserID()
	if err != nil {
		return fmt.Errorf("recupero ID utente fallito: %w", err)
	}

	playlists, err := spotify.GetPlaylists()
	if err != nil {
		return fmt.Errorf("recupero playlist fallito: %w", err)
	}

	personalPlaylists := filterPersonalPlaylists(playlists, userID)
	if len(personalPlaylists) == 0 {
		fmt.Println("Nessuna playlist personale trovata")
		return nil
	}

	fmt.Printf("Backup di %d playlist personali in corso...\n\n", len(personalPlaylists))
	log.Info("backup_all_started",
		"total_playlists", len(personalPlaylists),
		"user_id", userID,
	)

	successCount := backupPlaylists(personalPlaylists, userID)

	fmt.Printf("\nBackup completato: %d/%d playlist salvate\n", successCount, len(personalPlaylists))
	log.Info("backup_all_completed",
		"success_count", successCount,
		"total_playlists", len(personalPlaylists),
	)

	return nil
}

func filterPersonalPlaylists(playlists []api.SimplePlaylist, userID string) []api.SimplePlaylist {
	personal := make([]api.SimplePlaylist, 0, len(playlists))
	for _, playlist := range playlists {
		if playlist.Owner.ID == userID {
			personal = append(personal, playlist)
		}
	}
	return personal
}

func backupPlaylists(playlists []api.SimplePlaylist, userID string) int {
	successCount := 0

	for _, playlist := range playlists {
		fmt.Printf("  Backup di '%s'...\n", playlist.Name)
		log.Info("backup_single_started",
			"playlist_name", playlist.Name,
			"playlist_id", playlist.ID,
		)

		_, err := spotify.SavePlaylistAsJSON(playlist, userID)
		if err != nil {
			fmt.Printf("  Errore nel salvataggio di '%s': %v\n", playlist.Name, err)
			log.Error("backup_single_failed", err,
				"playlist_name", playlist.Name,
			)
			continue
		}

		fmt.Printf("  '%s' salvata\n", playlist.Name)
		successCount++
	}

	return successCount
}
