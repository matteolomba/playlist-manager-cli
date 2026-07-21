package terminal

import (
	"fmt"
	"strings"
)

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
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	NeedsLyrics    bool   `json:"needs_lyrics,omitempty"`
	NeedsWebSearch bool   `json:"needs_web_search,omitempty"`
	CustomPrompt   string `json:"custom_prompt,omitempty"`
	MaxSuggestions int    `json:"max_suggestions,omitempty"`
}

// OrphanConfig holds configuration for orphan liked songs feature.
type OrphanConfig struct {
	PlaylistName        string   `json:"playlist_name"`
	ExcludedPlaylistIDs []string `json:"excluded_playlist_ids,omitempty"`
}

// AIConfig holds the configuration for AI playlist sorting.
type AIConfig struct {
	Playlists    []AIPlaylist  `json:"playlists"`
	OrphanConfig *OrphanConfig `json:"orphan_config,omitempty"`
}

// ValidationError represents a validation error for a config entry
type ValidationError struct {
	Index   int
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("playlist[%d].%s: %s", e.Index, e.Field, e.Message)
}

// ValidateAIConfig validates the AI configuration and returns any errors
func ValidateAIConfig(cfg *AIConfig) []ValidationError {
	var errors []ValidationError

	if cfg == nil {
		return errors
	}

	for i, playlist := range cfg.Playlists {
		// Validate ID
		if strings.TrimSpace(playlist.ID) == "" {
			errors = append(errors, ValidationError{
				Index:   i,
				Field:   "id",
				Message: "ID cannot be empty",
			})
		}

		// Validate Name
		if strings.TrimSpace(playlist.Name) == "" {
			errors = append(errors, ValidationError{
				Index:   i,
				Field:   "name",
				Message: "name cannot be empty",
			})
		}

		// Validate Description
		if strings.TrimSpace(playlist.Description) == "" {
			errors = append(errors, ValidationError{
				Index:   i,
				Field:   "description",
				Message: "description cannot be empty (AI needs it for classification)",
			})
		}

		// Validate MaxSuggestions
		if playlist.MaxSuggestions < 0 {
			errors = append(errors, ValidationError{
				Index:   i,
				Field:   "max_suggestions",
				Message: "max_suggestions cannot be negative",
			})
		}
	}

	return errors
}
