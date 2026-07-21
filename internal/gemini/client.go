package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/genai"

	"playlist-manager/internal/lyrics"
	"playlist-manager/pkg/logger"
)

var (
	numRegex = regexp.MustCompile(`\b([1-9]\d*)\b`)
)

const (
	maxRetries = 3
	baseDelay  = 500 * time.Millisecond
)

// Client wraps the Gemini generative AI client
type Client struct {
	genAIClient *genai.Client
	modelName   string
	cache       map[string]*ClassificationResponse // cache: trackKey -> classification
	cacheMutex  sync.RWMutex
}

// NewClient creates a new Gemini client with the provided API key
func NewClient(ctx context.Context, apiKey string) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("gemini API key is required")
	}

	clientConfig := &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	}

	genAIClient, err := genai.NewClient(ctx, clientConfig)
	if err != nil {
		logger.Error("failed_to_create_gemini_client", err, nil)
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	logger.Info("gemini_client_initialized", map[string]interface{}{
		"model": "gemini-1.5-flash",
	})

	return &Client{
		genAIClient: genAIClient,
		modelName:   "gemini-1.5-flash",
		cache:       make(map[string]*ClassificationResponse),
	}, nil
}

// GenerateContent sends a prompt to Gemini and returns the generated text
func (c *Client) GenerateContent(ctx context.Context, prompt string) (string, error) {
	return c.GenerateContentWithConfig(ctx, prompt, nil)
}

// GenerateContentWithConfig sends a prompt to Gemini with optional config (e.g., JSON mode, tools)
func (c *Client) GenerateContentWithConfig(ctx context.Context, prompt string, config *genai.GenerateContentConfig) (string, error) {
	if c.genAIClient == nil {
		return "", fmt.Errorf("gemini client is not initialized")
	}

	contents := []*genai.Content{
		{
			Parts: []*genai.Part{
				{Text: prompt},
			},
		},
	}

	var err error
	var resp *genai.GenerateContentResponse

	// Retry loop with exponential backoff
	for attempt := 0; attempt < maxRetries; attempt++ {
		resp, err = c.genAIClient.Models.GenerateContent(ctx, c.modelName, contents, config)
		if err == nil {
			break
		}

		if attempt < maxRetries-1 {
			delay := baseDelay * time.Duration(attempt+1)
			logger.Warn("gemini_retry", map[string]interface{}{
				"attempt": attempt + 1,
				"error":   err.Error(),
				"delay":   delay.String(),
			})
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
	}

	if err != nil {
		return "", fmt.Errorf("content generation failed after %d retries: %w", maxRetries, err)
	}

	if resp == nil || len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates in Gemini response")
	}

	candidate := resp.Candidates[0]
	if candidate.Content == nil || len(candidate.Content.Parts) == 0 {
		return "", fmt.Errorf("empty content in Gemini response")
	}

	return candidate.Content.Parts[0].Text, nil
}

// TrackInfo contains metadata for a track to be analyzed
type TrackInfo struct {
	Name       string
	Artists    []string
	Genres     []string
	Album      string // optional, album name
	Popularity int    // optional, 0-100 popularity score
}

// AIPlaylist represents a target playlist for AI sorting
type AIPlaylist struct {
	ID             string
	Name           string
	Description    string
	NeedsLyrics    bool
	NeedsWebSearch bool
	CustomPrompt   string
	MaxSuggestions int
}

// ClassificationResponse is the structured JSON response from Gemini
type ClassificationResponse struct {
	PlaylistIndex  int             `json:"playlist_index"`
	Confidence     float64         `json:"confidence"`
	Reasoning      string          `json:"reasoning"`
	SuggestedSongs []SuggestedSong `json:"suggested_songs,omitempty"`
}

// SuggestedSong represents a song suggestion from Gemini
type SuggestedSong struct {
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Reason string `json:"reason"`
}

// SuggestionResponse is the JSON response for song suggestions
type SuggestionResponse struct {
	Suggestions []SuggestedSong `json:"suggestions"`
}

// SuggestSongs generates song suggestions for a playlist
func (c *Client) SuggestSongs(ctx context.Context, playlistName, playlistDescription string, sampleTracks []TrackInfo, count int) ([]SuggestedSong, error) {
	if c.genAIClient == nil {
		return nil, fmt.Errorf("gemini client is not initialized")
	}

	prompt := buildSuggestionPrompt(playlistName, playlistDescription, sampleTracks, count)

	jsonConfig := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
	}

	response, err := c.GenerateContentWithConfig(ctx, prompt, jsonConfig)
	if err != nil {
		return nil, fmt.Errorf("suggestion generation failed: %w", err)
	}

	suggestions, err := parseSuggestionResponse(response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse suggestions: %w", err)
	}

	return suggestions, nil
}

func buildSuggestionPrompt(playlistName, description string, sampleTracks []TrackInfo, count int) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf(`You are a music curator assistant. Suggest %d songs that would fit well in the playlist "%s".

Playlist description: %s

`, count, playlistName, description))

	if len(sampleTracks) > 0 {
		builder.WriteString("Songs already in this playlist (for reference, do NOT suggest these):\n")
		for _, track := range sampleTracks {
			builder.WriteString(fmt.Sprintf("- %s by %s\n", track.Name, strings.Join(track.Artists, ", ")))
		}
		builder.WriteString("\n")
	}

	builder.WriteString(fmt.Sprintf(`Respond with a JSON object containing a "suggestions" array with %d objects, each having:
- "title": the song title
- "artist": the artist name  
- "reason": a brief explanation of why this song fits the playlist

Example:
{"suggestions": [{"title": "Song Name", "artist": "Artist Name", "reason": "Fits the mood because..."}]}

Respond with JSON only: `, count))

	return builder.String()
}

func parseSuggestionResponse(response string) ([]SuggestedSong, error) {
	response = strings.TrimSpace(response)

	// Extract JSON from response
	jsonStr := response
	if idx := strings.Index(response, "{"); idx != -1 {
		jsonStr = response[idx:]
		if endIdx := strings.LastIndex(jsonStr, "}"); endIdx != -1 {
			jsonStr = jsonStr[:endIdx+1]
		}
	}

	var result SuggestionResponse
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return result.Suggestions, nil
}

// AnalyzeTrack determines the best playlist for a track using AI
func (c *Client) AnalyzeTrack(ctx context.Context, track TrackInfo, destinations []AIPlaylist) (*ClassificationResponse, error) {
	if len(destinations) == 0 {
		return nil, fmt.Errorf("no destination playlists provided")
	}

	// Check cache first
	cacheKey := c.buildCacheKey(track)
	c.cacheMutex.RLock()
	if cached, ok := c.cache[cacheKey]; ok {
		c.cacheMutex.RUnlock()
		return cached, nil
	}
	c.cacheMutex.RUnlock()

	customPrompt := ""
	needsSearch := false
	needsLyrics := false
	for _, dest := range destinations {
		if dest.CustomPrompt != "" && customPrompt == "" {
			customPrompt = dest.CustomPrompt
		}
		if dest.NeedsWebSearch {
			needsSearch = true
		}
		if dest.NeedsLyrics {
			needsLyrics = true
		}
	}

	// Fetch lyrics if needed
	trackLyrics := ""
	if needsLyrics && len(track.Artists) > 0 {
		trackLyrics = lyrics.GetLyrics(track.Artists[0], track.Name)
	}

	prompt := buildClassificationPrompt(track, destinations, customPrompt, trackLyrics)

	// Use JSON mode with optional search grounding
	jsonConfig := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
	}
	if needsSearch {
		jsonConfig.Tools = []*genai.Tool{
			{GoogleSearch: &genai.GoogleSearch{}},
		}
	}

	response, err := c.GenerateContentWithConfig(ctx, prompt, jsonConfig)
	if err != nil {
		return nil, fmt.Errorf("track analysis failed: %w", err)
	}

	classification, parseErr := parseClassificationResponse(response, len(destinations))
	if parseErr != nil {
		// Fallback: try legacy integer parsing
		index := extractPlaylistIndex(response, len(destinations))
		if index != -1 {
			classification = &ClassificationResponse{
				PlaylistIndex: index + 1,
				Confidence:    0.5,
				Reasoning:     "Parsed from legacy format",
			}
			logger.Warn("legacy_parse_fallback", map[string]interface{}{
				"track": track.Name,
			})
		} else {
			logger.Warn("failed_to_parse_gemini_response", map[string]interface{}{
				"response":           response,
				"track":              track.Name,
				"destinations_count": len(destinations),
			})
			return nil, fmt.Errorf("invalid response format from Gemini")
		}
	}

	// Cache the result
	c.cacheMutex.Lock()
	c.cache[cacheKey] = classification
	c.cacheMutex.Unlock()

	return classification, nil
}

// buildCacheKey creates a deterministic key for track caching
func (c *Client) buildCacheKey(track TrackInfo) string {
	// Normalize: lowercase, sort artists, join genres
	artists := make([]string, len(track.Artists))
	copy(artists, track.Artists)
	// Simple sort (bubble sort for small arrays)
	for i := 0; i < len(artists)-1; i++ {
		for j := i + 1; j < len(artists); j++ {
			if artists[i] > artists[j] {
				artists[i], artists[j] = artists[j], artists[i]
			}
		}
	}
	genres := make([]string, len(track.Genres))
	copy(genres, track.Genres)
	// Sort genres
	for i := 0; i < len(genres)-1; i++ {
		for j := i + 1; j < len(genres); j++ {
			if genres[i] > genres[j] {
				genres[i], genres[j] = genres[j], genres[i]
			}
		}
	}
	return strings.ToLower(strings.Join([]string{track.Name, strings.Join(artists, ","), strings.Join(genres, ",")}, "||"))
}

func buildClassificationPrompt(track TrackInfo, destinations []AIPlaylist, customPrompt, trackLyrics string) string {
	var builder strings.Builder

	if customPrompt != "" {
		builder.WriteString(customPrompt)
		builder.WriteString("\n\n")
	} else {
		builder.WriteString(`You are a music curator assistant. Classify the given song into the most appropriate playlist based on its genre, style, and mood.

Rules:
1. Analyze the song's artists, genres, and typical musical style.
2. Match it to the playlist whose description best fits the song's vibe.
3. If multiple playlists could fit, choose the one with the closest thematic match.
4. You may search the web for additional information about the song if needed.
5. If lyrics are provided, analyze the themes and content of the lyrics.
6. Respond with a JSON object containing: playlist_index (integer 1-N), confidence (float 0.0-1.0), reasoning (string explaining why), and optionally suggested_songs (array of {title, artist, reason}).

Example response format:
{"playlist_index": 1, "confidence": 0.9, "reasoning": "Classic rock anthem from the 70s"}

`)
	}

	builder.WriteString("Classify this song:\n\nSong: ")
	builder.WriteString(track.Name)
	builder.WriteString("\nArtists: ")
	builder.WriteString(strings.Join(track.Artists, ", "))

	if len(track.Genres) > 0 {
		builder.WriteString("\nGenres: ")
		builder.WriteString(strings.Join(track.Genres, ", "))
	}

	if track.Album != "" {
		builder.WriteString("\nAlbum: ")
		builder.WriteString(track.Album)
	}

	if track.Popularity > 0 {
		builder.WriteString(fmt.Sprintf("\nPopularity: %d/100", track.Popularity))
	}

	if trackLyrics != "" {
		builder.WriteString("\n\nLyrics (excerpt):\n")
		builder.WriteString(trackLyrics)
	}

	builder.WriteString("\n\nAvailable playlists:\n")
	for i, dest := range destinations {
		builder.WriteString(fmt.Sprintf("%d. %s - %s\n", i+1, dest.Name, dest.Description))
	}

	builder.WriteString("\nRespond with JSON only, no extra text: ")

	return builder.String()
}

// extractPlaylistIndex extracts the first valid playlist number from the response.
// Handles formats like "2", "Playlist 2", "2.", "Number: 2", etc.
func extractPlaylistIndex(response string, maxPlaylists int) int {
	response = strings.TrimSpace(response)

	// Find all numbers in the response
	matches := numRegex.FindAllString(response, -1)
	if len(matches) == 0 {
		return -1
	}

	// Use the first valid number
	for _, match := range matches {
		num, err := strconv.Atoi(match)
		if err != nil {
			continue
		}
		if num >= 1 && num <= maxPlaylists {
			return num - 1 // 0-based index
		}
	}

	return -1
}

// parseClassificationResponse parses the JSON response from Gemini
func parseClassificationResponse(response string, maxPlaylists int) (*ClassificationResponse, error) {
	response = strings.TrimSpace(response)

	// Try to extract JSON from the response (might be wrapped in markdown)
	jsonStr := response
	if idx := strings.Index(response, "{"); idx != -1 {
		jsonStr = response[idx:]
		if endIdx := strings.LastIndex(jsonStr, "}"); endIdx != -1 {
			jsonStr = jsonStr[:endIdx+1]
		}
	}

	var classification ClassificationResponse
	if err := json.Unmarshal([]byte(jsonStr), &classification); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Validate playlist_index
	if classification.PlaylistIndex < 1 || classification.PlaylistIndex > maxPlaylists {
		return nil, fmt.Errorf("playlist_index %d out of range 1-%d", classification.PlaylistIndex, maxPlaylists)
	}

	// Clamp confidence to 0-1
	if classification.Confidence < 0 {
		classification.Confidence = 0
	}
	if classification.Confidence > 1 {
		classification.Confidence = 1
	}

	return &classification, nil
}

// Helper functions for pointer types
func float32Ptr(v float64) *float32 {
	f := float32(v)
	return &f
}

func intPtr(v int) *int {
	return &v
}
