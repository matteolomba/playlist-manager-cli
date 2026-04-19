# AI Sorting Specification

## Overview

The AI sorting feature uses Google Gemini 1.5 Flash model to automatically classify tracks from a source playlist into destination playlists based on musical characteristics (genre, artist, mood, etc.).

## Architecture

### Components

- **AI Client** (`internal/gemini/client.go`): Wrapper around Google Gemini API
- **AI Orchestrator** (`pkg/terminal/ai.go`): Coordinates the sorting process
- **Configuration** (`pkg/terminal/types.go`): Stores AI playlist destinations and descriptions

### Model

- **Model**: `gemini-1.5-flash`
- **Provider**: Google Generative AI API
- **API Key**: Configured via `GEMINI_API_KEY` environment variable

## Workflow

```
1. User invokes: playlist-manager ai sort <source_playlist_id>
2. System loads:
   - Source playlist tracks (from Spotify)
   - Destination playlists configuration (from data/ai_config.json)
3. For each track in source playlist:
   a. Extract metadata: name, artists, genres
   b. Send classification prompt to Gemini with track info + destination descriptions
   c. Receive playlist index response
   d. Move track to selected destination playlist
4. Report statistics: tracks moved, errors encountered
5. Update logs
```

## Prompt Structure

The classification prompt includes:

```
Analyze this song and determine which playlist it belongs to:

Song: <track name>
Artists: <artist 1>, <artist 2>, ...
Genres: <genre 1>, <genre 2>, ...  (if available)

Available playlists:
1. <Playlist A> - <Description A>
2. <Playlist B> - <Description B>
...

Respond with only the playlist number (1, 2, 3, etc.) without any explanation.
```

## Configuration Format

AI playlists are stored in `data/ai_config.json`:

```json
{
  "playlists": [
    {
      "id": "spotify_playlist_id_123",
      "name": "Rock Classics",
      "description": "Energetic rock music from the 70s-90s"
    }
  ]
}
```

## API

### `gemini.NewClient(ctx, apiKey) *Client`

Creates a new Gemini client.

**Parameters:**
- `ctx`: Context for API calls
- `apiKey`: Google Gemini API key (required, non-empty)

**Returns:**
- `*Client`: Initialized client
- `error`: If API key is missing or client creation fails

### `(*Client) AnalyzeTrack(ctx, trackInfo, destinations) (int, error)`

Analyzes a single track and returns the best matching destination playlist index.

**Parameters:**
- `ctx`: Context for the request
- `trackInfo`: `TrackInfo{Name, Artists[], Genres[]}`
- `destinations`: Slice of `AIPlaylist{ID, Name, Description}`

**Returns:**
- `int`: Index of selected destination (0-based), or -1 on failure
- `error`: If analysis fails or response is invalid

## Data Structures

### `TrackInfo` (internal/gemini)

```go
type TrackInfo struct {
    Name    string      // Track title
    Artists []string    // Artist names
    Genres  []string    // Musical genres (from Spotify artist data)
}
```

### `AIPlaylist` (internal/gemini)

```go
type AIPlaylist struct {
    ID          string  // Spotify playlist ID
    Name        string  // Playlist name
    Description string  // User-provided description for AI classification
}
```

## Error Handling

- **Missing API Key**: Application fails to start (required configuration)
- **Empty API Response**: Warning logged, track skipped (not moved)
- **Invalid Index**: Warning logged, track skipped
- **Network Errors**: Error returned, sorting aborted

## Logging

All AI operations use structured logging with fields:

- `gemini_client_initialized` - model name
- `gemini_response_parse_failed` - track name, response, destinations count
- `track_analysis_failed` - error details

## Limits & Rate Limits

- **Batch Processing**: Tracks processed sequentially (not in parallel) to avoid rate limits
- **Current no explicit rate limiting** - relies on Gemini API quota
- **Model Context**: Gemini 1.5 Flash supports large context windows; prompts remain small

## Future Improvements

- Parallel track analysis with rate limiting
- Caching of track classifications for similar tracks
- Feedback loop: allow user to correct misclassifications and re-train
- Multiple AI provider support (OpenAI, Anthropic)
- Confidence score thresholds for automated vs. manual review
