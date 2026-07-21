package spotify

import (
	"fmt"

	api "github.com/zmb3/spotify/v2"
)

// FilterPersonalPlaylists returns only playlists owned by the given userID
func FilterPersonalPlaylists(playlists []api.SimplePlaylist, userID string) []api.SimplePlaylist {
	var personal []api.SimplePlaylist
	for _, p := range playlists {
		if p.Owner.ID == userID {
			personal = append(personal, p)
		}
	}
	return personal
}

// FindPlaylistByID finds a playlist by ID. If userID is provided, also checks ownership.
// If userID is empty, matches only by ID.
func FindPlaylistByID(playlists []api.SimplePlaylist, userID, playlistID string) *api.SimplePlaylist {
	for _, playlist := range playlists {
		if string(playlist.ID) == playlistID {
			if userID == "" || playlist.Owner.ID == userID {
				return &playlist
			}
		}
	}
	return nil
}

// FindPlaylistByIDFromAPI fetches all playlists and finds one by ID
func FindPlaylistByIDFromAPI(playlistID string) (*api.SimplePlaylist, error) {
	playlists, err := GetPlaylists()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch playlists: %w", err)
	}

	if p := FindPlaylistByID(playlists, "", playlistID); p != nil {
		return p, nil
	}

	return nil, fmt.Errorf("playlist with ID '%s' not found", playlistID)
}
