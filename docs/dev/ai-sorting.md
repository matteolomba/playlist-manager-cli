# AI Sorting Specification

## Overview

The AI sorting feature uses Google Gemini 1.5 Flash model to automatically classify tracks from a source playlist into destination playlists based on musical characteristics (genre, artist, mood, lyrics, etc.).

## Architecture

### Components

- **AI Client** (`internal/gemini/client.go`): Wrapper around Google Gemini API with JSON mode, search grounding, and lyrics support
- **Lyrics Provider** (`internal/lyrics/lyrics.go`): Fetches song lyrics from lyrics.ovh API with local caching
- **AI Orchestrator** (`pkg/terminal/ai.go`): Coordinates the sorting and suggestion process
- **Configuration** (`pkg/terminal/types.go`): Stores AI playlist destinations, descriptions, and orphan config

### Model

- **Model**: `gemini-1.5-flash`
- **Provider**: Google Generative AI API
- **API Key**: Configured via `GEMINI_API_KEY` environment variable

## Workflow

### Sorting

```
1. User invokes: playlist-manager ai sort <source_playlist_id>
2. System loads:
   - Source playlist tracks (from Spotify)
   - Destination playlists configuration (from data/ai_config.json)
3. For each track in source playlist:
   a. Extract metadata: name, artists, genres, album, popularity
   b. Fetch lyrics if needs_lyrics=true (from lyrics.ovh, cached)
   c. Build classification prompt (custom or default)
   d. Send to Gemini with JSON mode + optional search grounding
   e. Parse ClassificationResponse: {playlist_index, confidence, reasoning}
   f. Move track to selected destination playlist
4. Report statistics: tracks moved, errors encountered
5. Update logs
```

### Song Suggestion

```
1. User invokes: playlist-manager ai suggest <playlist_id>
2. System loads:
   - Playlist config (name, description)
   - Sample tracks (up to 10)
3. Gemini generates N suggestions with title, artist, reason
4. Each suggestion searched on Spotify
5. Output: table or JSON with Spotify links
6. Interactive mode: user selects tracks, creates playlist
```

### Orphan Songs (NO AI)

```
1. User invokes: playlist-manager orphans
2. System loads all liked songs
3. System loads all track IDs from all playlists
4. Filters: liked songs not in any playlist
5. Applies exclusions from config/CLI flags
6. Output: table or JSON
7. Optional: create playlist with orphaned tracks
```

## Prompt Structure

### Classification Prompt (Default)

```
You are a music curator assistant. Classify the given song into the most appropriate playlist.

Rules:
1. Analyze the song's artists, genres, and typical musical style.
2. Match it to the playlist whose description best fits the song's vibe.
3. If multiple playlists could fit, choose the one with the closest thematic match.
4. You may search the web for additional information about the song if needed.
5. If lyrics are provided, analyze the themes and content of the lyrics.
6. Respond with a JSON object containing: playlist_index, confidence, reasoning, suggested_songs.

Classify this song:
Song: <track name>
Artists: <artist 1>, <artist 2>
Genres: <genre 1>, <genre 2>
Album: <album name>
Popularity: <0-100>
Lyrics (excerpt): <first 2000 chars>

Available playlists:
1. <Playlist A> - <Description A>
2. <Playlist B> - <Description B>

Respond with JSON only: {"playlist_index": 1, "confidence": 0.9, "reasoning": "..."}
```

### Custom Prompt

When `custom_prompt` is set in playlist config, it replaces the default instruction. The JSON output format and playlist list are still appended.

### Suggestion Prompt

```
You are a music curator assistant. Suggest N songs that would fit well in the playlist "Name".

Playlist description: <description>

Songs already in this playlist (for reference, do NOT suggest these):
- Song 1 by Artist 1
- Song 2 by Artist 2

Respond with a JSON object containing a "suggestions" array with N objects, each having:
- "title": the song title
- "artist": the artist name
- "reason": a brief explanation of why this song fits the playlist
```

## Configuration Format

### AI Config (`data/ai_config.json`)

```json
{
  "playlists": [
    {
      "id": "spotify_playlist_id",
      "name": "Rock Classics",
      "description": "Energetic rock music from the 70s-90s",
      "needs_lyrics": false,
      "needs_web_search": false,
      "custom_prompt": "",
      "max_suggestions": 5
    },
    {
      "id": "spotify_playlist_id_2",
      "name": "Liricisti",
      "description": "Rap con testo impegnato",
      "needs_lyrics": true,
      "custom_prompt": "Sei un esperto di hip-hop italiano..."
    }
  ],
  "orphan_config": {
    "playlist_name": "Likes senza playlist",
    "excluded_playlist_ids": ["temp_playlist_id"]
  }
}
```

## API

### `gemini.NewClient(ctx, apiKey) *Client`

Creates a new Gemini client.

### `(*Client) AnalyzeTrack(ctx, trackInfo, destinations) (*ClassificationResponse, error)`

Analyzes a track and returns structured classification.

**Returns:**
- `*ClassificationResponse`: `{PlaylistIndex, Confidence, Reasoning, SuggestedSongs}`
- `error`: If analysis fails

### `(*Client) SuggestSongs(ctx, playlistName, description, sampleTracks, count) ([]SuggestedSong, error)`

Generates song suggestions for a playlist.

### `spotify.SearchTrackOnSpotify(title, artist) (*FullTrack, error)`

Searches for a track on Spotify.

### `spotify.CreatePlaylist(name, trackIDs) (*FullPlaylist, error)`

Creates a new playlist with tracks.

### `spotify.GetOrphanedLikedSongs(excludedIDs) ([]SavedTrack, error)`

Returns liked songs not in any playlist.

### `lyrics.GetLyrics(artist, title) string`

Fetches lyrics with caching and fallback.

## Data Structures

### `ClassificationResponse` (internal/gemini)

```go
type ClassificationResponse struct {
    PlaylistIndex  int             `json:"playlist_index"`
    Confidence     float64         `json:"confidence"`
    Reasoning      string          `json:"reasoning"`
    SuggestedSongs []SuggestedSong `json:"suggested_songs,omitempty"`
}
```

### `SuggestedSong` (internal/gemini)

```go
type SuggestedSong struct {
    Title  string `json:"title"`
    Artist string `json:"artist"`
    Reason string `json:"reason"`
}
```

### `AIPlaylist` (internal/gemini)

```go
type AIPlaylist struct {
    ID             string
    Name           string
    Description    string
    NeedsLyrics    bool
    NeedsWebSearch bool
    CustomPrompt   string
    MaxSuggestions int
}
```

## Error Handling

- **Missing API Key**: Application fails to start (required configuration)
- **Empty API Response**: Warning logged, track skipped
- **Invalid JSON**: Fallback to legacy integer parsing
- **Lyrics API unavailable**: Proceed without lyrics, log warning
- **Network Errors**: Retry with backoff (3 attempts, 500ms base)

## Logging

All AI operations use structured logging with fields:

- `gemini_client_initialized` - model name
- `gemini_retry` - attempt, error, delay
- `legacy_parse_fallback` - track name
- `lyrics_cache_hit` / `lyrics_api_error` - artist, title
- `track_analysis_failed` - error, track name
- `track_move_failed` - track name, destination

## Limits

- **Batch Processing**: Tracks processed sequentially
- **Lyrics Cache**: Stored in `data/lyrics_cache/` as JSON
- **Lyrics Length**: Truncated to 2000 characters
- **Retry**: Max 3 attempts with linear backoff (500ms × attempt)
- **Spotify Batch**: 50 tracks read, 100 tracks write per batch
