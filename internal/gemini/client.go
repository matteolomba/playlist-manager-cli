package gemini

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/genai"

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
	cache       map[string]int // cache: trackKey -> playlist index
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
		cache:       make(map[string]int),
	}, nil
}

// GenerateContent sends a prompt to Gemini and returns the generated text
func (c *Client) GenerateContent(ctx context.Context, prompt string) (string, error) {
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
		resp, err = c.genAIClient.Models.GenerateContent(ctx, c.modelName, contents, nil)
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
	ID          string
	Name        string
	Description string
}

// AnalyzeTrack determines the best playlist for a track using AI
func (c *Client) AnalyzeTrack(ctx context.Context, track TrackInfo, destinations []AIPlaylist) (int, error) {
	if len(destinations) == 0 {
		return -1, fmt.Errorf("no destination playlists provided")
	}

	// Check cache first
	cacheKey := c.buildCacheKey(track)
	c.cacheMutex.RLock()
	if cachedIndex, ok := c.cache[cacheKey]; ok {
		c.cacheMutex.RUnlock()
		return cachedIndex, nil
	}
	c.cacheMutex.RUnlock()

	prompt := buildClassificationPrompt(track, destinations)

	response, err := c.GenerateContent(ctx, prompt)
	if err != nil {
		return -1, fmt.Errorf("track analysis failed: %w", err)
	}

	index := extractPlaylistIndex(response, len(destinations))
	if index == -1 {
		logger.Warn("failed_to_parse_gemini_response", map[string]interface{}{
			"response":           response,
			"track":              track.Name,
			"destinations_count": len(destinations),
		})
		return -1, fmt.Errorf("invalid response format from Gemini")
	}

	// Cache the result
	c.cacheMutex.Lock()
	c.cache[cacheKey] = index
	c.cacheMutex.Unlock()

	return index, nil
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

func buildClassificationPrompt(track TrackInfo, destinations []AIPlaylist) string {
	var builder strings.Builder

	builder.WriteString(`You are a music curator assistant. Classify the given song into the most appropriate playlist based on its genre, style, and mood.

Rules:
1. Analyze the song's artists, genres, and typical musical style.
2. Match it to the playlist whose description best fits the song's vibe.
3. If multiple playlists could fit, choose the one with the closest thematic match.
4. Respond with ONLY a single integer (1, 2, 3, ...) corresponding to the playlist number.
5. Do NOT add any explanation, punctuation, or extra text.

Examples:

Example 1:
Song: "Bohemian Rhapsody"
Artists: Queen
Genres: rock, classic rock, progressive rock

Available playlists:
1. Rock Classics - Energetic rock music from the 70s-90s
2. Pop Hits - Popular pop songs from all eras
3. Chill Vibes - Relaxing music for studying

Response: 1

Example 2:
Song: "Blinding Lights"
Artists: The Weeknd
Genres: synth-pop, electronic, R&B

Available playlists:
1. 80s Nostalgia - Songs that sound like the 80s
2. Workout Pump - High energy gym music
3. Evening Chill - Smooth tunes for the evening

Response: 1

Now classify this song:

Song: `)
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

	builder.WriteString("\n\nAvailable playlists:\n")
	for i, dest := range destinations {
		builder.WriteString(fmt.Sprintf("%d. %s - %s\n", i+1, dest.Name, dest.Description))
	}

	builder.WriteString("\nResponse: ")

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

// Helper functions for pointer types
func float32Ptr(v float64) *float32 {
	f := float32(v)
	return &f
}

func intPtr(v int) *int {
	return &v
}
