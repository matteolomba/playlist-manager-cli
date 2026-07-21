package terminal

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"playlist-manager/internal/config"
	"playlist-manager/internal/gemini"
	"playlist-manager/internal/spotify"
	"playlist-manager/pkg/utils"
	"strconv"
	"strings"

	"github.com/savioxavier/termlink"
	api "github.com/zmb3/spotify/v2"

	log "playlist-manager/pkg/logger"
)

const aiConfigPath = "data/ai_config.json"

// LoadAIConfig loads AI configuration from file.
func LoadAIConfig() (*AIConfig, error) {
	if _, err := os.Stat(aiConfigPath); os.IsNotExist(err) {
		return &AIConfig{Playlists: []AIPlaylist{}}, nil
	}

	data, err := os.ReadFile(aiConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read AI config file: %w", err)
	}

	var cfg AIConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse AI config: %w", err)
	}

	// Validate config and log warnings
	if validationErrors := ValidateAIConfig(&cfg); len(validationErrors) > 0 {
		for _, ve := range validationErrors {
			log.Warn("ai_config_validation_error", map[string]interface{}{
				"index":   ve.Index,
				"field":   ve.Field,
				"message": ve.Message,
			})
		}
	}

	return &cfg, nil
}

// SaveAIConfig saves AI configuration to file.
func SaveAIConfig(cfg *AIConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal AI config: %w", err)
	}

	if err := os.WriteFile(aiConfigPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write AI config file: %w", err)
	}

	log.Info("ai_config_saved", map[string]interface{}{
		"path": aiConfigPath,
	})
	return nil
}

// AIMenu displays the AI management menu.
func AIMenu() error {
	cfg, err := LoadAIConfig()
	if err != nil {
		log.Error("ai_config_load_failed", err, nil)
		return err
	}

	for {
		displayAIMenuHeader()

		selection, err := readMenuSelection()
		if err != nil {
			return err
		}

		switch selection {
		case 0:
			fmt.Println("🔙 Ritorno al menu principale...")
			return nil
		case 1:
			utils.ClearTerminal()
			if err := showAIPlaylists(); err != nil {
				return err
			}
		case 2:
			utils.ClearTerminal()
			if err := showSpotifyPlaylists(); err != nil {
				return err
			}
		case 3:
			utils.ClearTerminal()
			if err := addAIPlaylistMenu(cfg); err != nil {
				return err
			}
		case 4:
			utils.ClearTerminal()
			if err := removeAIPlaylistMenu(cfg); err != nil {
				return err
			}
		case 5:
			utils.ClearTerminal()
			if err := editAIPlaylistDescriptionMenu(cfg); err != nil {
				return err
			}
		case 6:
			utils.ClearTerminal()
			if err := aiSortMenu(); err != nil {
				return err
			}
		case 7:
			utils.ClearTerminal()
			if err := aiSuggestMenu(); err != nil {
				return err
			}
		default:
			fmt.Println("❌ Scelta non valida")
		}

		fmt.Printf("\n⏎ Premi invio per continuare...")
		fmt.Scanf("\n\n")
		utils.ClearTerminal()
	}
}

func displayAIMenuHeader() {
	utils.ClearTerminal()
	fmt.Println("========================================================")
	fmt.Println("🤖 Playlist Manager 🤖")
	fmt.Println("✨ Sviluppato da " + termlink.ColorLink("Matteo Lombardi", "https://github.com/matteolomba", "italic yellow") + " ✨")
	fmt.Println("========================================================")
	displayAuthStatus()
	fmt.Println("========================================================")
	fmt.Println("🤖 -> Gestione AI <- 🤖")
	fmt.Println("========================================================")
	fmt.Printf("🔙 0. Torna al menu principale\n")

	options := []struct {
		emoji string
		label string
	}{
		{"👁️", "Visualizza playlist configurate per AI"},
		{"📋", "Visualizza playlist Spotify disponibili"},
		{"➕", "Aggiungi playlist alla configurazione AI"},
		{"🗑️", "Rimuovi playlist dalla configurazione AI"},
		{"✏️", "Modifica descrizione playlist AI"},
		{"🔄", "Smista playlist con AI"},
		{"💡", "Suggerisci canzoni per playlist"},
	}

	for index, option := range options {
		fmt.Printf("%s %d. %s\n", option.emoji, index+1, option.label)
	}

	fmt.Println("========================================================")
	fmt.Print("❓ Cosa vuoi fare? ")
}

func showAIPlaylists() error {
	cfg, err := LoadAIConfig()
	if err != nil {
		log.Error("ai_config_load_failed", err, nil)
		return err
	}

	fmt.Println("===========================================")
	fmt.Println("🤖 -> Playlist AI Configurate <- 🤖")
	fmt.Println("===========================================")

	if len(cfg.Playlists) == 0 {
		fmt.Println()
		fmt.Println("🕵️ Nessuna playlist configurata per l'AI")
		fmt.Println("   Usa l'opzione 'Aggiungi playlist alla configurazione AI'")
		return nil
	}

	for index, playlist := range cfg.Playlists {
		fmt.Printf("\n🔗 %d. %s\n", index+1, playlist.Name)
		fmt.Printf("   📄 ID: %s\n", playlist.ID)
		fmt.Printf("   📝 Descrizione: %s\n", playlist.Description)
		fmt.Println()
	}

	return nil
}

func showSpotifyPlaylists() error {
	if !spotify.IsAuthenticated() {
		fmt.Println("❌ Devi essere autenticato per vedere le playlist Spotify")
		fmt.Println("   Torna al menu principale e seleziona l'opzione di autenticazione")
		return nil
	}

	personalPlaylists, err := getPersonalPlaylists()
	if err != nil {
		log.Error("spotify_playlists_fetch_failed", err, nil)
		return err
	}

	if len(personalPlaylists) == 0 {
		fmt.Println("❌ Nessuna playlist personale trovata")
		return nil
	}

	fmt.Println("🎵 Le tue playlist personali:")
	fmt.Println("============================")

	for index, playlist := range personalPlaylists {
		fmt.Printf("🎵 %d. %s\n", index+1, playlist.Name)
		fmt.Printf("   📄 ID: %s\n", playlist.ID)
		fmt.Println()
	}

	return nil
}

func getPersonalPlaylists() ([]api.SimplePlaylist, error) {
	playlists, err := spotify.GetPlaylists()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch playlists: %w", err)
	}

	userID, err := spotify.GetUserID()
	if err != nil {
		return nil, fmt.Errorf("failed to get user ID: %w", err)
	}

	var personalPlaylists []api.SimplePlaylist
	for _, playlist := range playlists {
		if playlist.Owner.ID == userID {
			personalPlaylists = append(personalPlaylists, playlist)
		}
	}

	return personalPlaylists, nil
}

func addAIPlaylistMenu(cfg *AIConfig) error {
	fmt.Println("==============================================")
	fmt.Println("➕ -> Aggiunta Playlist AI <- ➕")
	fmt.Println("==============================================")
	fmt.Println()

	if !spotify.IsAuthenticated() {
		fmt.Println("❌ Devi essere autenticato per aggiungere playlist")
		fmt.Println("   Torna al menu principale e seleziona l'opzione di autenticazione")
		return nil
	}

	personalPlaylists, err := getPersonalPlaylists()
	if err != nil {
		return err
	}

	if len(personalPlaylists) == 0 {
		fmt.Println("❌ Nessuna playlist personale trovata")
		return nil
	}

	selectedPlaylist, err := selectPlaylistFromList(personalPlaylists, "Quale playlist vuoi aggiungere?")
	if err != nil {
		return err
	}

	if selectedPlaylist == nil {
		return nil
	}

	if isPlaylistInConfig(cfg, string(selectedPlaylist.ID)) {
		fmt.Printf("⚠️  La playlist '%s' è già configurata per l'AI\n", selectedPlaylist.Name)
		return nil
	}

	description := readPlaylistDescription(selectedPlaylist.Name)
	if description == "" {
		fmt.Println("❌ Descrizione vuota, operazione annullata")
		return nil
	}

	aiPlaylist := AIPlaylist{
		ID:          string(selectedPlaylist.ID),
		Name:        selectedPlaylist.Name,
		Description: description,
	}

	cfg.Playlists = append(cfg.Playlists, aiPlaylist)

	if err := SaveAIConfig(cfg); err != nil {
		return err
	}

	fmt.Printf("✅ Playlist '%s' aggiunta alla configurazione AI\n", selectedPlaylist.Name)
	waitForEnter()

	return nil
}

func selectPlaylistFromList(playlists []api.SimplePlaylist, prompt string) (*api.SimplePlaylist, error) {
	fmt.Println("🎵 Playlist personali disponibili:")
	fmt.Println("===================================")

	for index, playlist := range playlists {
		fmt.Printf("🎵 %d. %s - %s\n", index+1, playlist.Name, playlist.ID)
	}

	fmt.Println("🔙 0. Annulla")
	fmt.Println()
	fmt.Printf("❓ %s ", prompt)

	var selection int
	if _, err := fmt.Scan(&selection); err != nil {
		return nil, err
	}

	if selection == 0 {
		return nil, nil
	}

	if selection < 1 || selection > len(playlists) {
		fmt.Println("❌ Selezione non valida")
		return nil, nil
	}

	return &playlists[selection-1], nil
}

func isPlaylistInConfig(cfg *AIConfig, playlistID string) bool {
	for _, playlist := range cfg.Playlists {
		if playlist.ID == playlistID {
			return true
		}
	}
	return false
}

func readPlaylistDescription(playlistName string) string {
	fmt.Printf("\n📝 Inserisci una descrizione per la playlist '%s':\n", playlistName)
	fmt.Println("   (Questa descrizione aiuterà l'AI a capire quando mettere le canzoni in questa playlist)")
	fmt.Print("   Descrizione: ")

	var description string
	fmt.Scanln(&description)
	return description
}

func removeAIPlaylistMenu(cfg *AIConfig) error {
	if len(cfg.Playlists) == 0 {
		fmt.Println("❌ Nessuna playlist configurata da rimuovere")
		return nil
	}

	utils.ClearTerminal()
	fmt.Println("🗑️ -> Rimozione Playlist AI <- 🗑️")
	fmt.Println("=================================")

	for index, playlist := range cfg.Playlists {
		fmt.Printf("🎵 %d. %s\n", index+1, playlist.Name)
	}

	fmt.Println("🔙 0. Annulla")
	fmt.Println()
	fmt.Print("❓ Quale playlist vuoi rimuovere? ")

	var selection int
	if _, err := fmt.Scan(&selection); err != nil {
		return err
	}

	if selection == 0 {
		return nil
	}

	if selection < 1 || selection > len(cfg.Playlists) {
		fmt.Println("❌ Selezione non valida")
		return nil
	}

	removedPlaylist := cfg.Playlists[selection-1]
	cfg.Playlists = append(cfg.Playlists[:selection-1], cfg.Playlists[selection:]...)

	if err := SaveAIConfig(cfg); err != nil {
		return err
	}

	fmt.Printf("✅ Playlist '%s' rimossa dalla configurazione AI\n", removedPlaylist.Name)
	waitForEnter()

	return nil
}

func editAIPlaylistDescriptionMenu(cfg *AIConfig) error {
	if len(cfg.Playlists) == 0 {
		fmt.Println("❌ Nessuna playlist configurata da modificare")
		return nil
	}

	utils.ClearTerminal()
	fmt.Println("✏️ -> Modifica Descrizione Playlist AI <- ✏️")
	fmt.Println("===========================================")

	for index, playlist := range cfg.Playlists {
		fmt.Printf("🎵 %d. %s\n", index+1, playlist.Name)
		fmt.Printf("   📝 Descrizione attuale: %s\n", playlist.Description)
		fmt.Println()
	}

	fmt.Println("🔙 0. Annulla")
	fmt.Println()
	fmt.Print("❓ Quale playlist vuoi modificare? ")

	var selection int
	if _, err := fmt.Scan(&selection); err != nil {
		return err
	}

	if selection == 0 {
		return nil
	}

	if selection < 1 || selection > len(cfg.Playlists) {
		fmt.Println("❌ Selezione non valida")
		return nil
	}

	playlist := &cfg.Playlists[selection-1]

	fmt.Printf("\n📝 Descrizione attuale per '%s':\n", playlist.Name)
	fmt.Printf("   %s\n", playlist.Description)
	fmt.Println()
	fmt.Print("✏️  Nuova descrizione: ")

	var description string
	fmt.Scanln(&description)

	if description == "" {
		fmt.Println("❌ Descrizione vuota, operazione annullata")
		return nil
	}

	playlist.Description = description

	if err := SaveAIConfig(cfg); err != nil {
		return err
	}

	fmt.Printf("✅ Descrizione aggiornata per '%s'\n", playlist.Name)
	waitForEnter()

	return nil
}

func aiSortMenu() error {
	fmt.Println("🤖 -> Smistamento Playlist con AI <- 🤖")
	fmt.Println("=======================================")
	fmt.Println()

	appConfig, err := config.Load()
	if err != nil {
		log.Error("config_load_failed", err, nil)
		fmt.Printf("❌ Errore nel caricamento della configurazione: %v\n", err)
		return nil
	}

	if appConfig.GeminiAPIKey == "" {
		fmt.Println("❌ Errore: API key di Gemini non configurata nel file .env")
		fmt.Println("   Aggiungi GEMINI_API_KEY=YOUR_API_KEY nel file .env")
		fmt.Println("   Ottieni la chiave da: https://makersuite.google.com/app/apikey")
		return nil
	}

	ctx := context.Background()
	geminiClient, err := gemini.NewClient(ctx, appConfig.GeminiAPIKey)
	if err != nil {
		log.Error("gemini_init_failed", err, nil)
		fmt.Printf("❌ Errore: %v\n", err)
		return err
	}

	aiConfig, err := LoadAIConfig()
	if err != nil {
		log.Error("ai_config_load_failed", err, nil)
		return err
	}

	if len(aiConfig.Playlists) == 0 {
		fmt.Println("❌ Nessuna playlist configurata per l'AI")
		fmt.Println("   Usa l'opzione 'Configura playlist per AI' per aggiungere playlist")
		return nil
	}

	personalPlaylists, err := getPersonalPlaylists()
	if err != nil {
		log.Error("spotify_playlists_fetch_failed", err, nil)
		return err
	}

	if len(personalPlaylists) == 0 {
		fmt.Println("❌ Nessuna playlist personale trovata")
		return nil
	}

	sourcePlaylist, err := selectSourcePlaylist(personalPlaylists)
	if err != nil {
		return err
	}

	if sourcePlaylist == nil {
		return nil
	}

	destinationPlaylists := filterValidDestinationPlaylists(aiConfig.Playlists, personalPlaylists)
	if len(destinationPlaylists) == 0 {
		fmt.Println("❌ Nessuna playlist di destinazione valida trovata")
		fmt.Println("   Verifica che le playlist configurate esistano ancora")
		return nil
	}

	if !confirmSortOperation(sourcePlaylist.Name, destinationPlaylists) {
		fmt.Println("🔙 Operazione annullata")
		return nil
	}

	utils.ClearTerminal()
	return executeAISort(ctx, geminiClient, sourcePlaylist, destinationPlaylists)
}

func selectSourcePlaylist(playlists []api.SimplePlaylist) (*api.SimplePlaylist, error) {
	fmt.Println("🎵 Playlist personali disponibili come sorgente:")
	fmt.Println("===============================================")

	for index, playlist := range playlists {
		fmt.Printf("🎵 %d. %s\n", index+1, playlist.Name)
	}

	fmt.Println("🔙 0. Annulla")
	fmt.Println()
	fmt.Print("❓ Quale playlist vuoi smistare con l'AI? ")

	var selection int
	if _, err := fmt.Scan(&selection); err != nil {
		return nil, err
	}

	if selection == 0 {
		fmt.Println("🔙 Operazione annullata")
		return nil, nil
	}

	if selection < 1 || selection > len(playlists) {
		fmt.Println("❌ Selezione non valida")
		return nil, nil
	}

	return &playlists[selection-1], nil
}

func filterValidDestinationPlaylists(configuredPlaylists []AIPlaylist, availablePlaylists []api.SimplePlaylist) []AIPlaylist {
	availableIDs := make(map[string]bool)
	for _, playlist := range availablePlaylists {
		availableIDs[string(playlist.ID)] = true
	}

	var validPlaylists []AIPlaylist
	for _, playlist := range configuredPlaylists {
		if availableIDs[playlist.ID] {
			validPlaylists = append(validPlaylists, playlist)
		}
	}

	return validPlaylists
}

func confirmSortOperation(sourceName string, destinationPlaylists []AIPlaylist) bool {
	fmt.Println("🎯 Playlist di destinazione configurate:")
	fmt.Println("=======================================")

	for index, playlist := range destinationPlaylists {
		fmt.Printf("%d. %s\n", index+1, playlist.Name)
		fmt.Printf("   📝 %s\n", playlist.Description)
		fmt.Println()
	}

	fmt.Printf("⚠️  ATTENZIONE: Questa operazione sposterà le tracce dalla playlist '%s' nelle playlist configurate.\n", sourceName)
	fmt.Print("   Vuoi continuare? (s/n): ")

	var confirm string
	fmt.Scan(&confirm)
	return confirm == "s" || confirm == "S"
}

func executeAISort(ctx context.Context, geminiClient *gemini.Client, sourcePlaylist *api.SimplePlaylist, destinationPlaylists []AIPlaylist) error {
	tracks, err := spotify.GetTracks(sourcePlaylist.ID)
	if err != nil {
		log.Error("source_tracks_fetch_failed", err, map[string]interface{}{
			"playlist_name": sourcePlaylist.Name,
		})
		return fmt.Errorf("failed to fetch source tracks: %w", err)
	}

	if len(tracks) == 0 {
		return fmt.Errorf("la playlist sorgente è vuota")
	}

	fmt.Printf("🤖 Smistamento della playlist '%s' con AI\n", sourcePlaylist.Name)
	fmt.Println("==============================================")
	fmt.Println()
	fmt.Println("⏳ Analisi delle tracce in corso...")
	fmt.Println()

	tracksMoved := 0
	geminiPlaylists := convertToGeminiPlaylists(destinationPlaylists)

	for index, track := range tracks {
		if !isTrackValid(track) {
			continue
		}

		trackInfo := extractTrackInfo(*track.Track.Track)
		classification, err := geminiClient.AnalyzeTrack(ctx, trackInfo, geminiPlaylists)

		if err != nil {
			log.Warn("track_analysis_failed", map[string]interface{}{
				"error":      err.Error(),
				"track_name": trackInfo.Name,
			})
			continue
		}

		destinationIndex := classification.PlaylistIndex - 1 // Convert to 0-based
		destinationPlaylist := destinationPlaylists[destinationIndex]

		if err := moveTrackToDestination(track, trackInfo, sourcePlaylist, destinationPlaylist); err != nil {
			log.Error("track_move_failed", err, map[string]interface{}{
				"track_name":       trackInfo.Name,
				"destination_name": destinationPlaylist.Name,
			})
			continue
		}

		fmt.Printf("✅ %d/%d: '%s' spostata in '%s' (confidence: %.0f%%)\n",
			index+1, len(tracks), trackInfo.Name, destinationPlaylist.Name, classification.Confidence*100)
		tracksMoved++
	}

	fmt.Println()
	fmt.Printf("🎉 Smistamento completato! %d tracce spostate.\n", tracksMoved)
	return nil
}

func isTrackValid(track api.PlaylistItem) bool {
	return track.Track.Track != nil && track.Track.Track.ID != ""
}

func extractTrackInfo(track api.FullTrack) gemini.TrackInfo {
	artists := make([]string, len(track.Artists))
	for index, artist := range track.Artists {
		artists[index] = artist.Name
	}

	genres := extractUniqueGenres(track.Artists)

	return gemini.TrackInfo{
		Name:       track.Name,
		Artists:    artists,
		Genres:     genres,
		Album:      track.Album.Name,
		Popularity: int(track.Popularity),
	}
}

func extractUniqueGenres(artists []api.SimpleArtist) []string {
	genreSet := make(map[string]bool)
	var genres []string

	for _, artist := range artists {
		if artist.ID == "" {
			continue
		}

		details, err := spotify.GetArtistDetails(api.ID(artist.ID))
		if err != nil {
			log.Warn("artist_details_fetch_failed", map[string]interface{}{
				"error":       err.Error(),
				"artist_name": artist.Name,
			})
			continue
		}

		for _, genre := range details.Genres {
			if !genreSet[genre] {
				genreSet[genre] = true
				genres = append(genres, genre)
			}
		}
	}

	return genres
}

func moveTrackToDestination(track api.PlaylistItem, trackInfo gemini.TrackInfo, sourcePlaylist *api.SimplePlaylist, destinationPlaylist AIPlaylist) error {
	destinationID := api.ID(destinationPlaylist.ID)

	if trackExistsInPlaylist(track.Track.Track.ID, destinationID) {
		fmt.Printf("⏭️  '%s' già presente in '%s'\n", trackInfo.Name, destinationPlaylist.Name)
		return nil
	}

	if err := spotify.AddTracksToPlaylist([]api.ID{track.Track.Track.ID}, destinationID); err != nil {
		return fmt.Errorf("failed to add track to destination: %w", err)
	}

	if err := spotify.RemoveTracksFromPlaylist([]api.ID{track.Track.Track.ID}, sourcePlaylist.ID); err != nil {
		return fmt.Errorf("failed to remove track from source: %w", err)
	}

	return nil
}

func trackExistsInPlaylist(trackID api.ID, playlistID api.ID) bool {
	tracks, err := spotify.GetTracks(playlistID)
	if err != nil {
		return false
	}

	for _, track := range tracks {
		if track.Track.Track != nil && track.Track.Track.ID == trackID {
			return true
		}
	}

	return false
}

func convertToGeminiPlaylists(playlists []AIPlaylist) []gemini.AIPlaylist {
	result := make([]gemini.AIPlaylist, len(playlists))
	for index, playlist := range playlists {
		result[index] = gemini.AIPlaylist{
			ID:             playlist.ID,
			Name:           playlist.Name,
			Description:    playlist.Description,
			NeedsLyrics:    playlist.NeedsLyrics,
			NeedsWebSearch: playlist.NeedsWebSearch,
			CustomPrompt:   playlist.CustomPrompt,
			MaxSuggestions: playlist.MaxSuggestions,
		}
	}
	return result
}

// AISortPlaylist sorts a playlist using AI (exported for CLI usage).
func AISortPlaylist(sourcePlaylistID string) error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	appConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione: %w", err)
	}

	if appConfig.GeminiAPIKey == "" {
		return fmt.Errorf("API key di Gemini non configurata")
	}

	ctx := context.Background()
	geminiClient, err := gemini.NewClient(ctx, appConfig.GeminiAPIKey)
	if err != nil {
		return fmt.Errorf("errore nell'inizializzazione del client Gemini: %w", err)
	}

	playlists, err := spotify.GetPlaylists()
	if err != nil {
		return fmt.Errorf("errore nel recupero delle playlist: %w", err)
	}

	userID, err := spotify.GetUserID()
	if err != nil {
		return fmt.Errorf("errore nel recupero dell'ID utente: %w", err)
	}

	sourcePlaylist := spotify.FindPlaylistByID(playlists, userID, sourcePlaylistID)
	if sourcePlaylist == nil {
		return fmt.Errorf("playlist sorgente con ID '%s' non trovata", sourcePlaylistID)
	}

	aiConfig, err := LoadAIConfig()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione AI: %w", err)
	}

	if len(aiConfig.Playlists) == 0 {
		return fmt.Errorf("nessuna playlist configurata per l'AI")
	}

	destinationPlaylists := filterValidDestinationPlaylists(aiConfig.Playlists, playlists)
	if len(destinationPlaylists) == 0 {
		return fmt.Errorf("nessuna playlist di destinazione valida trovata")
	}

	return executeAISort(ctx, geminiClient, sourcePlaylist, destinationPlaylists)
}

func aiSuggestMenu() error {
	fmt.Println("💡 -> Suggerimenti Canzoni <- 💡")
	fmt.Println("=================================")
	fmt.Println()

	if !spotify.IsAuthenticated() {
		fmt.Println("❌ Devi essere autenticato per usare questa funzione")
		return nil
	}

	aiConfig, err := LoadAIConfig()
	if err != nil {
		log.Error("ai_config_load_failed", err, nil)
		return err
	}

	if len(aiConfig.Playlists) == 0 {
		fmt.Println("❌ Nessuna playlist configurata per l'AI")
		fmt.Println("   Usa l'opzione 'Aggiungi playlist alla configurazione AI' prima")
		return nil
	}

	// Show configured playlists
	fmt.Println("🎵 Playlist configurate:")
	for i, p := range aiConfig.Playlists {
		fmt.Printf("%d. %s\n", i+1, p.Name)
	}

	fmt.Println("🔙 0. Annulla")
	fmt.Println()
	fmt.Print("❓ Per quale playlist vuoi suggerimenti? ")

	var selection int
	if _, err := fmt.Scan(&selection); err != nil {
		return err
	}

	if selection == 0 {
		return nil
	}

	if selection < 1 || selection > len(aiConfig.Playlists) {
		fmt.Println("❌ Selezione non valida")
		return nil
	}

	selectedPlaylist := aiConfig.Playlists[selection-1]

	// Ask for count
	fmt.Print("\n❓ Quanti suggerimenti? (default 5): ")
	var countStr string
	fmt.Scanln(&countStr)
	count := 5
	if countStr != "" {
		if n, err := strconv.Atoi(countStr); err == nil && n > 0 {
			count = n
		}
	}

	// Get sample tracks
	tracks, err := spotify.GetTracks(api.ID(selectedPlaylist.ID))
	if err != nil {
		return fmt.Errorf("errore nel recupero delle tracce: %w", err)
	}

	sampleTracks := make([]gemini.TrackInfo, 0, 10)
	for i, track := range tracks {
		if i >= 10 {
			break
		}
		if track.Track.Track == nil {
			continue
		}
		artists := make([]string, len(track.Track.Track.Artists))
		for j, a := range track.Track.Track.Artists {
			artists[j] = a.Name
		}
		sampleTracks = append(sampleTracks, gemini.TrackInfo{
			Name:    track.Track.Track.Name,
			Artists: artists,
			Album:   track.Track.Track.Album.Name,
		})
	}

	// Create Gemini client
	appConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione: %w", err)
	}

	ctx := context.Background()
	geminiClient, err := gemini.NewClient(ctx, appConfig.GeminiAPIKey)
	if err != nil {
		return fmt.Errorf("errore nell'inizializzazione del client Gemini: %w", err)
	}

	type SuggestionResult struct {
		gemini.SuggestedSong
		SpotifyID  string
		SpotifyURL string
		Found      bool
	}

	var results []SuggestionResult
	seenTitles := make(map[string]bool)

	// fetchSuggestions fetches N suggestions and appends to results
	fetchSuggestions := func(n int) error {
		suggestions, err := geminiClient.SuggestSongs(ctx, selectedPlaylist.Name, selectedPlaylist.Description, sampleTracks, n)
		if err != nil {
			return fmt.Errorf("errore nel generare i suggerimenti: %w", err)
		}

		for _, s := range suggestions {
			key := strings.ToLower(s.Title + "||" + s.Artist)
			if seenTitles[key] {
				continue
			}
			seenTitles[key] = true

			result := SuggestionResult{SuggestedSong: s}
			track, err := spotify.SearchTrackOnSpotify(s.Title, s.Artist)
			if err == nil && track != nil {
				result.SpotifyID = string(track.ID)
				result.SpotifyURL = string(track.ExternalURLs["spotify"])
				result.Found = true
			}
			results = append(results, result)
		}
		return nil
	}

	// Initial fetch
	if err := fetchSuggestions(count); err != nil {
		return err
	}

	// Display suggestions
	displaySuggestions := func() {
		fmt.Printf("\n🎵 Suggerimenti per '%s' (%d totali):\n", selectedPlaylist.Name, len(results))
		fmt.Println("================================")
		for i, r := range results {
			status := "❌ Non trovato"
			if r.Found {
				status = "✅ Spotify"
			}
			fmt.Printf("%d. %s - %s    [%s]\n", i+1, r.Artist, r.Title, status)
			fmt.Printf("   💡 %s\n", r.Reason)
		}
	}

	displaySuggestions()

	// Interactive selection
	fmt.Println("\nSeleziona brani da aggiungere:")
	fmt.Println("  Numeri: 1,2,3    Range: 1-5    Tutti: all")
	fmt.Println("  Altri suggerimenti: more        Fine: done")

	var selectedIndices []int
	for {
		fmt.Print("> ")
		var input string
		fmt.Scanln(&input)
		input = strings.TrimSpace(input)

		switch strings.ToLower(input) {
		case "done":
			goto DONE_SUGGEST
		case "all":
			for i := range results {
				selectedIndices = append(selectedIndices, i)
			}
			goto DONE_SUGGEST
		case "more":
			fmt.Printf("⏳ Richiesta di altri %d suggerimenti a Gemini...\n", count)
			if err := fetchSuggestions(count); err != nil {
				fmt.Printf("❌ Errore: %v\n", err)
			} else {
				displaySuggestions()
			}
			fmt.Println("\nSeleziona brani da aggiungere:")
			fmt.Println("  Numeri: 1,2,3    Range: 1-5    Tutti: all    Fine: done")
		default:
			// Parse selection
			parts := strings.Split(input, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if strings.Contains(part, "-") {
					rangeParts := strings.Split(part, "-")
					if len(rangeParts) == 2 {
						start, err1 := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
						end, err2 := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
						if err1 == nil && err2 == nil && start >= 1 && end <= len(results) && start <= end {
							for i := start; i <= end; i++ {
								selectedIndices = append(selectedIndices, i-1)
							}
						}
					}
				} else {
					if num, err := strconv.Atoi(part); err == nil && num >= 1 && num <= len(results) {
						selectedIndices = append(selectedIndices, num-1)
					}
				}
			}
		}
	}

DONE_SUGGEST:
	if len(selectedIndices) == 0 {
		fmt.Println("Nessun brano selezionato.")
		return nil
	}

	// Deduplicate
	seen := make(map[int]bool)
	var uniqueIndices []int
	for _, idx := range selectedIndices {
		if !seen[idx] {
			seen[idx] = true
			uniqueIndices = append(uniqueIndices, idx)
		}
	}

	// Collect track IDs
	var trackIDs []api.ID
	for _, idx := range uniqueIndices {
		if results[idx].Found {
			trackIDs = append(trackIDs, api.ID(results[idx].SpotifyID))
		}
	}

	if len(trackIDs) == 0 {
		fmt.Println("Nessun brano trovato su Spotify.")
		return nil
	}

	// Ask for playlist name
	fmt.Print("\nNome nuova playlist: ")
	var newPlaylistName string
	fmt.Scanln(&newPlaylistName)
	newPlaylistName = strings.TrimSpace(newPlaylistName)

	if newPlaylistName == "" {
		newPlaylistName = "Suggerimenti " + selectedPlaylist.Name
	}

	// Create playlist
	playlist, err := spotify.CreatePlaylist(newPlaylistName, trackIDs)
	if err != nil {
		return fmt.Errorf("errore nella creazione della playlist: %w", err)
	}

	fmt.Printf("\n✅ Playlist '%s' creata con %d brani!\n", playlist.Name, len(trackIDs))
	return nil
}
