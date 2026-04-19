package terminal

// TrackDetails contains display information for a track.
type TrackDetails struct {
	ID     string
	Name   string
	Artist string
}

// Playlist represents a simplified playlist reference.
type Playlist struct {
	ID   string
	Name string
}

// LinkedPlaylist defines a relationship between source and destination playlists.
// Songs from Origin playlists are synchronized to Destination playlists.
type LinkedPlaylist struct {
	ID          string
	Name        string
	Origin      []Playlist
	Destination []Playlist
}

// AIPlaylist represents a playlist configured for AI-based sorting.
type AIPlaylist struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AIConfig holds the configuration for AI playlist sorting.
type AIConfig struct {
	Playlists []AIPlaylist `json:"playlists"`
}
