package lyrics

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildCacheKey(t *testing.T) {
	// Test that same input produces same key
	key1 := buildCacheKey("Queen", "Bohemian Rhapsody")
	key2 := buildCacheKey("queen", "bohemian rhapsody")
	key3 := buildCacheKey("  QUEEN  ", "  Bohemian Rhapsody  ")

	if key1 != key2 {
		t.Errorf("buildCacheKey() should be case-insensitive: %s != %s", key1, key2)
	}
	if key1 != key3 {
		t.Errorf("buildCacheKey() should trim spaces: %s != %s", key1, key3)
	}

	// Test that different input produces different key
	key4 := buildCacheKey("Queen", "We Will Rock You")
	if key1 == key4 {
		t.Error("buildCacheKey() should produce different keys for different input")
	}
}

func TestLoadFromCache(t *testing.T) {
	// Create a temporary cache directory
	tempDir := t.TempDir()
	originalCacheDir := cacheDir
	cacheDir = tempDir
	defer func() { cacheDir = originalCacheDir }()

	// Test cache miss
	key := "nonexistent"
	_, ok := loadFromCache(key)
	if ok {
		t.Error("loadFromCache() should return false for nonexistent key")
	}

	// Create a cache entry
	key = "testkey"
	lyrics := "Test lyrics content"
	saveToCache(key, lyrics)

	// Test cache hit
	cached, ok := loadFromCache(key)
	if !ok {
		t.Error("loadFromCache() should return true for existing key")
	}
	if cached != lyrics {
		t.Errorf("loadFromCache() = %s, want %s", cached, lyrics)
	}
}

func TestSaveToCache(t *testing.T) {
	// Create a temporary cache directory
	tempDir := t.TempDir()
	originalCacheDir := cacheDir
	cacheDir = tempDir
	defer func() { cacheDir = originalCacheDir }()

	key := "testkey"
	lyrics := "Test lyrics content"

	saveToCache(key, lyrics)

	// Verify file was created
	cachePath := filepath.Join(tempDir, key+".json")
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		t.Error("saveToCache() should create cache file")
	}
}

func TestGetLyricsEmptyInput(t *testing.T) {
	// Test with empty artist
	result := GetLyrics("", "title")
	if result != "" {
		t.Error("GetLyrics() should return empty string for empty artist")
	}

	// Test with empty title
	result = GetLyrics("artist", "")
	if result != "" {
		t.Error("GetLyrics() should return empty string for empty title")
	}
}
