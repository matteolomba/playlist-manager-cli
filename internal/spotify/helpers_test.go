package spotify

import (
	"testing"

	api "github.com/zmb3/spotify/v2"
)

func TestFilterPersonalPlaylists(t *testing.T) {
	playlists := []api.SimplePlaylist{
		{ID: "1", Name: "Playlist 1", Owner: api.User{ID: "user1"}},
		{ID: "2", Name: "Playlist 2", Owner: api.User{ID: "user2"}},
		{ID: "3", Name: "Playlist 3", Owner: api.User{ID: "user1"}},
	}

	result := FilterPersonalPlaylists(playlists, "user1")

	if len(result) != 2 {
		t.Errorf("FilterPersonalPlaylists() returned %d playlists, want 2", len(result))
	}

	if result[0].ID != "1" || result[1].ID != "3" {
		t.Errorf("FilterPersonalPlaylists() returned wrong playlists: %v", result)
	}
}

func TestFilterPersonalPlaylistsEmpty(t *testing.T) {
	playlists := []api.SimplePlaylist{
		{ID: "1", Name: "Playlist 1", Owner: api.User{ID: "user1"}},
	}

	result := FilterPersonalPlaylists(playlists, "user2")

	if len(result) != 0 {
		t.Errorf("FilterPersonalPlaylists() returned %d playlists, want 0", len(result))
	}
}

func TestFindPlaylistByID(t *testing.T) {
	playlists := []api.SimplePlaylist{
		{ID: "1", Name: "Playlist 1", Owner: api.User{ID: "user1"}},
		{ID: "2", Name: "Playlist 2", Owner: api.User{ID: "user2"}},
		{ID: "3", Name: "Playlist 3", Owner: api.User{ID: "user1"}},
	}

	// Find by ID only (no user filter)
	result := FindPlaylistByID(playlists, "", "2")
	if result == nil {
		t.Error("FindPlaylistByID() returned nil for existing ID")
	} else if result.ID != "2" {
		t.Errorf("FindPlaylistByID() returned wrong playlist: %s", result.ID)
	}

	// Find by ID and user
	result = FindPlaylistByID(playlists, "user1", "1")
	if result == nil {
		t.Error("FindPlaylistByID() returned nil for existing ID and user")
	} else if result.ID != "1" {
		t.Errorf("FindPlaylistByID() returned wrong playlist: %s", result.ID)
	}

	// Find by ID but wrong user
	result = FindPlaylistByID(playlists, "user2", "1")
	if result != nil {
		t.Error("FindPlaylistByID() should return nil when user doesn't match")
	}

	// Find non-existent ID
	result = FindPlaylistByID(playlists, "", "999")
	if result != nil {
		t.Error("FindPlaylistByID() should return nil for non-existent ID")
	}
}
