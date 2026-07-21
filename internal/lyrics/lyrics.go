package lyrics

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"playlist-manager/pkg/logger"
)

var (
	cacheDir        = "data/lyrics_cache"
	maxLyricsLength = 2000
	apiBaseURL      = "https://api.lyrics.ovh/v1"
	requestTimeout  = 10 * time.Second
)

var httpClient = &http.Client{Timeout: requestTimeout}

// lyricsResponse represents the API response from lyrics.ovh
type lyricsResponse struct {
	Lyrics string `json:"lyrics"`
	Plain  string `json:"plain"`
}

// cacheEntry represents a cached lyrics entry
type cacheEntry struct {
	Lyrics    string    `json:"lyrics"`
	FetchedAt time.Time `json:"fetched_at"`
}

// GetLyrics retrieves lyrics for a track. Returns empty string on failure.
func GetLyrics(artist, title string) string {
	if artist == "" || title == "" {
		return ""
	}

	// Check cache first
	cacheKey := buildCacheKey(artist, title)
	if cached, ok := loadFromCache(cacheKey); ok {
		logger.Debug("lyrics_cache_hit", map[string]interface{}{
			"artist": artist,
			"title":  title,
		})
		return cached
	}

	// Fetch from API
	lyrics := fetchFromAPI(artist, title)
	if lyrics == "" {
		return ""
	}

	// Truncate if needed
	if len(lyrics) > maxLyricsLength {
		lyrics = lyrics[:maxLyricsLength]
	}

	// Save to cache
	saveToCache(cacheKey, lyrics)

	return lyrics
}

// fetchFromAPI fetches lyrics from lyrics.ovh API
func fetchFromAPI(artist, title string) string {
	// URL encode the artist and title
	encodedArtist := strings.ReplaceAll(artist, "/", "%2F")
	encodedTitle := strings.ReplaceAll(title, "/", "%2F")
	url := fmt.Sprintf("%s/%s/%s", apiBaseURL, encodedArtist, encodedTitle)

	resp, err := httpClient.Get(url)
	if err != nil {
		logger.Warn("lyrics_api_error", map[string]interface{}{
			"error":  err.Error(),
			"artist": artist,
			"title":  title,
		})
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Warn("lyrics_api_not_found", map[string]interface{}{
			"status": resp.StatusCode,
			"artist": artist,
			"title":  title,
		})
		return ""
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Warn("lyrics_read_error", map[string]interface{}{
			"error": err.Error(),
		})
		return ""
	}

	var lyricsResp lyricsResponse
	if err := json.Unmarshal(body, &lyricsResp); err != nil {
		logger.Warn("lyrics_parse_error", map[string]interface{}{
			"error": err.Error(),
		})
		return ""
	}

	// Prefer plain lyrics (no formatting), fallback to lyrics
	lyrics := lyricsResp.Plain
	if lyrics == "" {
		lyrics = lyricsResp.Lyrics
	}

	return strings.TrimSpace(lyrics)
}

// buildCacheKey creates a deterministic cache key from artist and title
func buildCacheKey(artist, title string) string {
	normalized := strings.ToLower(strings.TrimSpace(artist) + "||" + strings.TrimSpace(title))
	hash := sha256.Sum256([]byte(normalized))
	return fmt.Sprintf("%x", hash)
}

// loadFromCache loads lyrics from local cache
func loadFromCache(key string) (string, bool) {
	cachePath := filepath.Join(cacheDir, key+".json")

	data, err := os.ReadFile(cachePath)
	if err != nil {
		return "", false
	}

	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return "", false
	}

	return entry.Lyrics, true
}

// saveToCache saves lyrics to local cache
func saveToCache(key, lyrics string) {
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		logger.Warn("lyrics_cache_dir_error", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	entry := cacheEntry{
		Lyrics:    lyrics,
		FetchedAt: time.Now(),
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return
	}

	cachePath := filepath.Join(cacheDir, key+".json")
	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		logger.Warn("lyrics_cache_write_error", map[string]interface{}{
			"error": err.Error(),
		})
	}
}
