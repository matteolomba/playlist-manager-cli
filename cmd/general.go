package cmd

import (
	"encoding/json"
	"fmt"
	"playlist-manager/internal/spotify"
	"playlist-manager/pkg/terminal"
	"strings"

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

// OrphanOptions holds options for the orphans command
type OrphanOptions struct {
	Create     bool
	DryRun     bool
	JSONOutput bool
	ExcludeIDs []string
}

// HandleOrphans finds liked songs not in any playlist
func HandleOrphans(opts OrphanOptions) error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	// Load orphan config from AI config
	aiConfig, err := terminal.LoadAIConfig()
	if err != nil {
		log.Warn("ai_config_load_failed", map[string]interface{}{
			"error": err.Error(),
		})
	}

	// Merge excluded IDs from config and CLI flags
	excludedIDs := make([]string, 0)
	if aiConfig.OrphanConfig != nil {
		excludedIDs = append(excludedIDs, aiConfig.OrphanConfig.ExcludedPlaylistIDs...)
	}
	excludedIDs = append(excludedIDs, opts.ExcludeIDs...)

	// Get orphaned songs
	orphans, err := spotify.GetOrphanedLikedSongs(excludedIDs)
	if err != nil {
		return fmt.Errorf("errore nel recupero dei brani orfani: %w", err)
	}

	if len(orphans) == 0 {
		fmt.Println("✅ Nessun brano orfano trovato! Tutti i tuoi like sono in almeno una playlist.")
		return nil
	}

	// Output
	if opts.JSONOutput {
		return outputOrphansJSON(orphans)
	}

	outputOrphansTable(orphans)

	// Create playlist if requested
	if opts.Create && !opts.DryRun {
		playlistName := "Likes senza playlist"
		if aiConfig.OrphanConfig != nil && aiConfig.OrphanConfig.PlaylistName != "" {
			playlistName = aiConfig.OrphanConfig.PlaylistName
		}

		var trackIDs []api.ID
		for _, track := range orphans {
			trackIDs = append(trackIDs, track.ID)
		}

		playlist, err := spotify.CreatePlaylist(playlistName, trackIDs)
		if err != nil {
			return fmt.Errorf("errore nella creazione della playlist: %w", err)
		}

		fmt.Printf("\n✅ Playlist '%s' creata con %d brani!\n", playlist.Name, len(trackIDs))
	} else if opts.DryRun {
		fmt.Println("\n🔍 Dry run: nessuna playlist creata.")
	}

	return nil
}

func outputOrphansJSON(orphans []api.SavedTrack) error {
	output := make([]map[string]interface{}, 0, len(orphans))
	for _, track := range orphans {
		artists := make([]string, len(track.Artists))
		for i, a := range track.Artists {
			artists[i] = a.Name
		}
		item := map[string]interface{}{
			"id":       string(track.ID),
			"title":    track.Name,
			"artist":   strings.Join(artists, ", "),
			"album":    track.Album.Name,
			"added_at": track.AddedAt,
		}
		output = append(output, item)
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func outputOrphansTable(orphans []api.SavedTrack) {
	fmt.Printf("\n🎵 Brani con like non presenti in nessuna playlist (%d):\n", len(orphans))
	fmt.Println("===================================================")

	for i, track := range orphans {
		artists := make([]string, len(track.Artists))
		for j, a := range track.Artists {
			artists[j] = a.Name
		}
		fmt.Printf("%d. %s - %s\n", i+1, strings.Join(artists, ", "), track.Name)
		fmt.Printf("   💿 %s\n", track.Album.Name)
	}
}
