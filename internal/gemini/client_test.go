package gemini

import (
	"testing"
)

func TestParseClassificationResponse(t *testing.T) {
	tests := []struct {
		name           string
		response       string
		maxPlaylists   int
		wantIndex      int
		wantConfidence float64
		wantErr        bool
	}{
		{
			name:           "valid JSON response",
			response:       `{"playlist_index": 2, "confidence": 0.85, "reasoning": "Rock anthem"}`,
			maxPlaylists:   3,
			wantIndex:      2,
			wantConfidence: 0.85,
			wantErr:        false,
		},
		{
			name:           "JSON with markdown wrapper",
			response:       "```json\n{\"playlist_index\": 1, \"confidence\": 0.9, \"reasoning\": \"Pop song\"}\n```",
			maxPlaylists:   3,
			wantIndex:      1,
			wantConfidence: 0.9,
			wantErr:        false,
		},
		{
			name:         "invalid JSON",
			response:     "not json",
			maxPlaylists: 3,
			wantErr:      true,
		},
		{
			name:         "index out of range",
			response:     `{"playlist_index": 5, "confidence": 0.7, "reasoning": "test"}`,
			maxPlaylists: 3,
			wantErr:      true,
		},
		{
			name:         "negative index",
			response:     `{"playlist_index": -1, "confidence": 0.7, "reasoning": "test"}`,
			maxPlaylists: 3,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseClassificationResponse(tt.response, tt.maxPlaylists)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseClassificationResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.PlaylistIndex != tt.wantIndex {
					t.Errorf("PlaylistIndex = %d, want %d", result.PlaylistIndex, tt.wantIndex)
				}
				if result.Confidence != tt.wantConfidence {
					t.Errorf("Confidence = %f, want %f", result.Confidence, tt.wantConfidence)
				}
			}
		})
	}
}

func TestExtractPlaylistIndex(t *testing.T) {
	tests := []struct {
		name         string
		response     string
		maxPlaylists int
		want         int
	}{
		{
			name:         "simple number",
			response:     "2",
			maxPlaylists: 3,
			want:         1, // 0-based
		},
		{
			name:         "number with period",
			response:     "1.",
			maxPlaylists: 3,
			want:         0,
		},
		{
			name:         "number in text",
			response:     "The answer is 3",
			maxPlaylists: 5,
			want:         2,
		},
		{
			name:         "no valid number",
			response:     "no number here",
			maxPlaylists: 3,
			want:         -1,
		},
		{
			name:         "number out of range",
			response:     "10",
			maxPlaylists: 3,
			want:         -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractPlaylistIndex(tt.response, tt.maxPlaylists)
			if got != tt.want {
				t.Errorf("extractPlaylistIndex() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestBuildCacheKey(t *testing.T) {
	client := &Client{}

	track1 := TrackInfo{
		Name:    "Test Song",
		Artists: []string{"Artist A", "Artist B"},
		Genres:  []string{"rock", "pop"},
	}

	track2 := TrackInfo{
		Name:    "Test Song",
		Artists: []string{"Artist B", "Artist A"}, // Different order
		Genres:  []string{"pop", "rock"},          // Different order
	}

	track3 := TrackInfo{
		Name:    "Different Song",
		Artists: []string{"Artist A", "Artist B"},
		Genres:  []string{"rock", "pop"},
	}

	key1 := client.buildCacheKey(track1)
	key2 := client.buildCacheKey(track2)
	key3 := client.buildCacheKey(track3)

	// Same content should produce same key (order-independent)
	if key1 != key2 {
		t.Errorf("Cache keys should be equal for same content with different order: %s != %s", key1, key2)
	}

	// Different content should produce different key
	if key1 == key3 {
		t.Errorf("Cache keys should be different for different content: %s == %s", key1, key3)
	}
}
