package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"playlist-manager/pkg/utils"
	"time"

	log "playlist-manager/pkg/logger"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	csrf "github.com/utrack/gin-csrf"
	api "github.com/zmb3/spotify/v2"
	apiauth "github.com/zmb3/spotify/v2/auth"
	"golang.org/x/oauth2"
	"gopkg.in/yaml.v3"
)

const (
	backupDirPath     = "data/backup"
	authDirPath       = "data/auth"
	playlistsDirPath  = "data/playlists"
	authVarsFilePath  = "data/auth/auth.yaml"
	authTokenFilePath = "data/auth/token.json"
	serverAddress     = ":8000"
	shutdownTimeout   = 10 * time.Second
	tracksPerBatch    = 50
	tracksPerAddBatch = 100
)

var (
	authVars      *authVarsModel
	authDone      bool
	authenticator *apiauth.Authenticator
	client        *api.Client
	backgroundCtx = context.Background()
	server        *http.Server
	authChannel   = make(chan *api.Client)
)

// Playlist represents a playlist for backup/restore operations
type Playlist struct {
	ID       api.ID   `json:"id"`
	Name     string   `json:"name"`
	TrackIDs []api.ID `json:"tracks"`
}

type authVarsModel struct {
	State   string `yaml:"csrfState"`
	AuthKey string `yaml:"authKey"`
}

// IsAuthenticated returns whether the user is authenticated
func IsAuthenticated() bool {
	return authDone
}

// Init initializes the Spotify API with required directories and server setup
func Init() error {
	if err := createRequiredDirectories(); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	if err := loadOrCreateAuthVars(); err != nil {
		return fmt.Errorf("failed to load authentication variables: %w", err)
	}

	setupAuthServer()
	return nil
}

func createRequiredDirectories() error {
	dirs := []string{backupDirPath, authDirPath, playlistsDirPath}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
		log.Info("directory_created", "path", dir)
	}
	return nil
}

func loadOrCreateAuthVars() error {
	vars, err := readAuthVars()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	if vars == nil || vars.AuthKey == "" || vars.State == "" {
		vars, err = createAuthVars()
		if err != nil {
			return fmt.Errorf("failed to create authentication variables: %w", err)
		}
	}

	authVars = vars
	return nil
}

func readAuthVars() (*authVarsModel, error) {
	data, err := os.ReadFile(authVarsFilePath)
	if errors.Is(err, os.ErrNotExist) {
		log.Warn("auth_vars_file_not_found", "path", authVarsFilePath)
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read auth vars file: %w", err)
	}

	vars := &authVarsModel{}
	if err := yaml.Unmarshal(data, vars); err != nil {
		return nil, fmt.Errorf("failed to parse auth vars: %w", err)
	}

	log.Info("auth_vars_loaded", "path", authVarsFilePath)
	return vars, nil
}

func createAuthVars() (*authVarsModel, error) {
	vars := &authVarsModel{
		State:   utils.RandomString(16),
		AuthKey: utils.RandomString(16),
	}

	data, err := yaml.Marshal(vars)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal auth vars: %w", err)
	}

	if err := os.WriteFile(authVarsFilePath, data, 0600); err != nil {
		return nil, fmt.Errorf("failed to write auth vars file: %w", err)
	}

	log.Info("auth_vars_created", "path", authVarsFilePath)
	return vars, nil
}

func setupAuthServer() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	store := cookie.NewStore([]byte(authVars.AuthKey))
	router.Use(sessions.Sessions("session", store))
	router.Use(csrf.Middleware(csrf.Options{
		Secret: authVars.State,
		ErrorFunc: func(c *gin.Context) {
			c.String(http.StatusBadRequest, "CSRF token mismatch")
			c.Abort()
		},
	}))

	server = &http.Server{
		Addr:    serverAddress,
		Handler: router,
	}

	router.GET("/api/auth", handleAuthCallback)
}

func startAuthServer() {
	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		log.Info("auth_server_closed")
	} else if err != nil {
		log.Fatal("auth_server_error", "error", err)
	}
}

// Auth authenticates the user with Spotify OAuth2
func Auth() error {
	authenticator = apiauth.New(
		apiauth.WithRedirectURL("http://127.0.0.1:8000/api/auth"),
		apiauth.WithScopes(
			apiauth.ScopeUserReadPrivate,
			apiauth.ScopePlaylistReadPrivate,
			apiauth.ScopePlaylistReadCollaborative,
			apiauth.ScopePlaylistModifyPrivate,
			apiauth.ScopePlaylistModifyPublic,
		),
	)

	token, err := readAuthToken()
	if err == nil && token != nil {
		return authenticateWithExistingToken(token)
	}

	return authenticateWithOAuthFlow()
}

func authenticateWithExistingToken(token *oauth2.Token) error {
	if !token.Valid() {
		log.Info("token_expired_refreshing")
		refreshedToken, err := authenticator.RefreshToken(backgroundCtx, token)
		if err != nil {
			return fmt.Errorf("failed to refresh token: %w", err)
		}
		token = refreshedToken
	}

	client = api.New(authenticator.Client(backgroundCtx, token))
	authDone = true
	log.Info("authentication_successful_with_existing_token")
	return nil
}

func authenticateWithOAuthFlow() error {
	authURL := authenticator.AuthURL(authVars.State)
	if authURL == "" {
		return errors.New("authentication URL not available")
	}

	log.Info("auth_url_generated", "url", authURL)
	fmt.Println("Open this URL to authenticate: " + authURL)

	go startAuthServer()
	log.Info("auth_server_started")

	client = <-authChannel
	log.Info("authentication_completed")

	if err := shutdownAuthServer(); err != nil {
		return fmt.Errorf("failed to shutdown auth server: %w", err)
	}

	authDone = true
	return nil
}

func shutdownAuthServer() error {
	shutdownCtx, cancel := context.WithTimeout(backgroundCtx, shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func handleAuthCallback(ginCtx *gin.Context) {
	token, err := authenticator.Token(backgroundCtx, authVars.State, ginCtx.Request)
	if err != nil {
		log.Error("token_retrieval_failed", "error", err)
		ginCtx.String(http.StatusBadRequest, "Authentication failed: "+err.Error())
		return
	}

	if err := saveAuthToken(token); err != nil {
		log.Error("token_save_failed", "error", err)
	}

	ginCtx.String(http.StatusOK, "Authentication successful. You can close this page.")
	authChannel <- api.New(authenticator.Client(backgroundCtx, token))
}

func readAuthToken() (*oauth2.Token, error) {
	data, err := os.ReadFile(authTokenFilePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read token file: %w", err)
	}

	token := &oauth2.Token{}
	if err := json.Unmarshal(data, token); err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	log.Info("auth_token_loaded", "path", authTokenFilePath)
	return token, nil
}

func saveAuthToken(token *oauth2.Token) error {
	data, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	if err := os.WriteFile(authTokenFilePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write token file: %w", err)
	}

	log.Info("auth_token_saved", "path", authTokenFilePath)
	return nil
}

// GetPlaylists returns the playlists of the authenticated user
func GetPlaylists() ([]api.SimplePlaylist, error) {
	user, err := client.CurrentUser(backgroundCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to get current user: %w", err)
	}

	result, err := client.GetPlaylistsForUser(backgroundCtx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get playlists: %w", err)
	}

	return result.Playlists, nil
}

// GetTracks returns all tracks from a playlist
func GetTracks(playlistID api.ID) ([]api.PlaylistItem, error) {
	return fetchPlaylistItems(playlistID, func(item api.PlaylistItem) bool {
		return true
	})
}

// GetTrackIDs returns only music track IDs from a playlist (excludes podcasts)
func GetTrackIDs(playlistID api.ID) ([]api.ID, error) {
	items, err := fetchPlaylistItems(playlistID, func(item api.PlaylistItem) bool {
		return item.Track.Track.ID != ""
	})
	if err != nil {
		return nil, err
	}

	trackIDs := make([]api.ID, 0, len(items))
	for _, item := range items {
		if item.Track.Track.ID == "" {
			log.Warn("skipping_unavailable_track", "playlist_id", playlistID)
			continue
		}
		trackIDs = append(trackIDs, item.Track.Track.ID)
	}

	return trackIDs, nil
}

func fetchPlaylistItems(playlistID api.ID, filter func(api.PlaylistItem) bool) ([]api.PlaylistItem, error) {
	result, err := client.GetPlaylistItems(backgroundCtx, playlistID)
	if err != nil {
		return nil, fmt.Errorf("failed to get playlist items: %w", err)
	}

	items := make([]api.PlaylistItem, 0, result.Total)
	for {
		for _, item := range result.Items {
			if filter(item) {
				items = append(items, item)
			}
		}

		err = client.NextPage(backgroundCtx, result)
		if errors.Is(err, api.ErrNoMorePages) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to fetch next page: %w", err)
		}
	}

	return items, nil
}

// GetUserID returns the ID of the authenticated user
func GetUserID() (string, error) {
	user, err := client.CurrentUser(backgroundCtx)
	if err != nil {
		return "", fmt.Errorf("failed to get current user: %w", err)
	}
	return user.ID, nil
}

// GetTrackDetails returns full track details for a list of track IDs
func GetTrackDetails(trackIDs []api.ID) ([]*api.FullTrack, error) {
	if len(trackIDs) == 0 {
		return []*api.FullTrack{}, nil
	}

	allTracks := make([]*api.FullTrack, 0, len(trackIDs))

	for i := 0; i < len(trackIDs); i += tracksPerBatch {
		end := i + tracksPerBatch
		if end > len(trackIDs) {
			end = len(trackIDs)
		}
		batch := trackIDs[i:end]

		tracks, err := client.GetTracks(backgroundCtx, batch)
		if err != nil {
			return nil, fmt.Errorf("failed to get tracks batch %d-%d: %w", i, end, err)
		}
		allTracks = append(allTracks, tracks...)
	}

	return allTracks, nil
}

// AddTracksToPlaylist adds tracks to a playlist in batches
func AddTracksToPlaylist(trackIDs []api.ID, playlistID api.ID) error {
	if len(trackIDs) == 0 {
		return nil
	}

	for i := 0; i < len(trackIDs); i += tracksPerAddBatch {
		end := i + tracksPerAddBatch
		if end > len(trackIDs) {
			end = len(trackIDs)
		}
		batch := trackIDs[i:end]

		if _, err := client.AddTracksToPlaylist(backgroundCtx, playlistID, batch...); err != nil {
			return fmt.Errorf("failed to add tracks batch %d-%d: %w", i, end, err)
		}
	}

	return nil
}

// RemoveTracksFromPlaylist removes tracks from a playlist
func RemoveTracksFromPlaylist(trackIDs []api.ID, playlistID api.ID) error {
	if _, err := client.RemoveTracksFromPlaylist(backgroundCtx, playlistID, trackIDs...); err != nil {
		return fmt.Errorf("failed to remove tracks: %w", err)
	}
	return nil
}

// SavePlaylistAsJSON saves a playlist backup to JSON file
func SavePlaylistAsJSON(playlist api.SimplePlaylist, userID string) (string, error) {
	trackIDs, err := GetTrackIDs(playlist.ID)
	if err != nil {
		return "", fmt.Errorf("failed to get track IDs: %w", err)
	}

	backup := Playlist{
		ID:       playlist.ID,
		Name:     playlist.Name,
		TrackIDs: trackIDs,
	}

	jsonData, err := json.Marshal(backup)
	if err != nil {
		return "", fmt.Errorf("failed to marshal playlist: %w", err)
	}

	backupDir := buildBackupDirectory(playlist, userID)
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}

	filePath := backupDir + "/" + string(playlist.ID) + ".json"
	if err := os.WriteFile(filePath, jsonData, 0644); err != nil {
		return "", fmt.Errorf("failed to write backup file: %w", err)
	}

	log.Info("playlist_backup_saved", "playlist_id", playlist.ID, "path", filePath)
	return backupDir, nil
}

func buildBackupDirectory(playlist api.SimplePlaylist, userID string) string {
	today := time.Now().Format("2006-01-02")

	if playlist.Owner.ID != userID {
		return fmt.Sprintf("%s/%s/altre/%s", backupDirPath, userID, today)
	}
	return fmt.Sprintf("%s/%s/%s", backupDirPath, userID, today)
}

// GetArtistDetails returns details for an artist
func GetArtistDetails(artistID api.ID) (*api.FullArtist, error) {
	artist, err := client.GetArtist(backgroundCtx, artistID)
	if err != nil {
		return nil, fmt.Errorf("failed to get artist details: %w", err)
	}
	return artist, nil
}

// SearchTrackOnSpotify searches for a track on Spotify by title and artist
func SearchTrackOnSpotify(title, artist string) (*api.FullTrack, error) {
	query := fmt.Sprintf("track:%s artist:%s", title, artist)
	results, err := client.Search(backgroundCtx, query, api.SearchTypeTrack)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	if results.Tracks == nil || len(results.Tracks.Tracks) == 0 {
		return nil, fmt.Errorf("no results found for '%s' by %s", title, artist)
	}

	// Return the first result
	track := &results.Tracks.Tracks[0]
	return track, nil
}

// CreatePlaylist creates a new playlist and adds tracks to it
func CreatePlaylist(name string, trackIDs []api.ID) (*api.FullPlaylist, error) {
	userID, err := GetUserID()
	if err != nil {
		return nil, fmt.Errorf("failed to get user ID: %w", err)
	}

	playlist, err := client.CreatePlaylistForUser(backgroundCtx, userID, name, "", false, false)
	if err != nil {
		return nil, fmt.Errorf("failed to create playlist: %w", err)
	}

	if len(trackIDs) > 0 {
		if err := AddTracksToPlaylist(trackIDs, playlist.ID); err != nil {
			return nil, fmt.Errorf("failed to add tracks: %w", err)
		}
	}

	return playlist, nil
}

// GetLikedSongs returns all liked songs for the authenticated user
func GetLikedSongs() ([]api.SavedTrack, error) {
	var allTracks []api.SavedTrack

	result, err := client.CurrentUsersTracks(backgroundCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to get liked songs: %w", err)
	}

	allTracks = append(allTracks, result.Tracks...)

	for {
		err = client.NextPage(backgroundCtx, result)
		if errors.Is(err, api.ErrNoMorePages) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to fetch next page of liked songs: %w", err)
		}
		allTracks = append(allTracks, result.Tracks...)
	}

	return allTracks, nil
}

// GetOrphanedLikedSongs returns liked songs that are not in any playlist
func GetOrphanedLikedSongs(excludedPlaylistIDs []string) ([]api.SavedTrack, error) {
	likedSongs, err := GetLikedSongs()
	if err != nil {
		return nil, err
	}

	// Build set of all track IDs in playlists
	playlistTrackIDs := make(map[api.ID]bool)

	playlists, err := GetPlaylists()
	if err != nil {
		return nil, fmt.Errorf("failed to get playlists: %w", err)
	}

	// Build exclusion set
	excludedIDs := make(map[string]bool)
	for _, id := range excludedPlaylistIDs {
		excludedIDs[id] = true
	}

	for _, playlist := range playlists {
		// Skip excluded playlists
		if excludedIDs[string(playlist.ID)] {
			continue
		}

		trackIDs, err := GetTrackIDs(playlist.ID)
		if err != nil {
			log.Warn("failed_to_get_playlist_tracks", map[string]interface{}{
				"playlist_id": playlist.ID,
				"error":       err.Error(),
			})
			continue
		}

		for _, trackID := range trackIDs {
			playlistTrackIDs[trackID] = true
		}
	}

	// Filter liked songs not in any playlist
	var orphans []api.SavedTrack
	for _, track := range likedSongs {
		if !playlistTrackIDs[track.ID] {
			orphans = append(orphans, track)
		}
	}

	return orphans, nil
}
