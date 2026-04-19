package cmd

import (
	"fmt"
	"playlist-manager/internal/spotify"

	log "playlist-manager/pkg/logger"

	api "github.com/zmb3/spotify/v2"
)

func HandleListPlaylists() error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	playlists, err := spotify.GetPlaylists()
	if err != nil {
		log.Error("playlist_retrieval_failed", "error", err)
		return fmt.Errorf("recupero playlist fallito: %w", err)
	}

	if len(playlists) == 0 {
		fmt.Println("Nessuna playlist trovata.")
		return nil
	}

	fmt.Println("Le tue playlist:")
	fmt.Println("==============")
	for index, playlist := range playlists {
		fmt.Printf("%d. %s (%s)\n", index+1, playlist.Name, playlist.ID)
	}

	return nil
}

func HandlePlaylistTracks(playlistID string) error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	tracks, err := spotify.GetTracks(api.ID(playlistID))
	if err != nil {
		log.Error("track_retrieval_failed", "error", err, "playlist_id", playlistID)
		return fmt.Errorf("recupero tracce fallito: %w", err)
	}

	if len(tracks) == 0 {
		fmt.Println("La playlist non contiene brani")
		return nil
	}

	fmt.Printf("Brani della playlist (totale: %d):\n", len(tracks))
	fmt.Println("=================================")
	for index, track := range tracks {
		if track.Track.Track != nil {
			fmt.Printf("%d. %s\n", index+1, track.Track.Track.Name)
		}
	}

	return nil
}
