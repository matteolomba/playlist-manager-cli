package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"playlist-manager/internal/config"
	"playlist-manager/internal/gemini"
	"playlist-manager/internal/spotify"
	"playlist-manager/pkg/terminal"
	"strconv"
	"strings"

	api "github.com/zmb3/spotify/v2"
)

// HandleAIList mostra le playlist configurate per AI
func HandleAIList() error {
	config, err := terminal.LoadAIConfig()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione AI: %v", err)
	}

	if len(config.Playlists) == 0 {
		fmt.Println("Nessuna playlist configurata per l'AI.")
		fmt.Println("Usa 'playlist-manager ai add <id> <description>' per aggiungere playlist.")
		return nil
	}

	fmt.Println("Playlist configurate per l'AI:")
	fmt.Println("================================")
	for i, p := range config.Playlists {
		fmt.Printf("%d. %s (%s)\n", i+1, p.Name, p.ID)
		fmt.Printf("   📝 %s\n", p.Description)
		fmt.Println()
	}

	return nil
}

// HandleAIPlaylists mostra le playlist Spotify disponibili
func HandleAIPlaylists() error {
	// Verifica autenticazione
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify. Avvia il programma senza argomenti per autenticarti")
	}

	pl, err := spotify.GetPlaylists()
	if err != nil {
		return fmt.Errorf("errore nel recupero delle playlist: %v", err)
	}

	userID, err := spotify.GetUserID()
	if err != nil {
		return fmt.Errorf("errore nel recupero dell'ID utente: %v", err)
	}

	var personalPlaylists []api.SimplePlaylist
	for _, p := range pl {
		if p.Owner.ID == userID {
			personalPlaylists = append(personalPlaylists, p)
		}
	}

	if len(personalPlaylists) == 0 {
		fmt.Println("Nessuna playlist personale trovata.")
		return nil
	}

	fmt.Println("Le tue playlist personali:")
	fmt.Println("==========================")
	for i, p := range personalPlaylists {
		fmt.Printf("%d. %s\n", i+1, p.Name)
		fmt.Printf("   ID: %s\n", p.ID)
		fmt.Println()
	}

	return nil
}

// HandleAIAdd aggiunge una playlist alla configurazione AI
func HandleAIAdd(playlistID, description string) error {
	// Verifica autenticazione
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify. Avvia il programma senza argomenti per autenticarti")
	}

	// Verifica che la playlist esista
	pl, err := spotify.GetPlaylists()
	if err != nil {
		return fmt.Errorf("errore nel recupero delle playlist: %v", err)
	}

	userID, err := spotify.GetUserID()
	if err != nil {
		return fmt.Errorf("errore nel recupero dell'ID utente: %v", err)
	}

	var targetPlaylist *api.SimplePlaylist
	for _, p := range pl {
		if p.Owner.ID == userID && string(p.ID) == playlistID {
			targetPlaylist = &p
			break
		}
	}

	if targetPlaylist == nil {
		return fmt.Errorf("playlist con ID '%s' non trovata o non di tua proprietà", playlistID)
	}

	// Carica configurazione attuale
	aiConfig, err := terminal.LoadAIConfig()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione AI: %v", err)
	}

	// Verifica se già presente
	for _, p := range aiConfig.Playlists {
		if p.ID == playlistID {
			return fmt.Errorf("playlist '%s' già configurata per l'AI", targetPlaylist.Name)
		}
	}

	// Aggiungi alla configurazione
	aiPlaylist := terminal.AIPlaylist{
		ID:          playlistID,
		Name:        targetPlaylist.Name,
		Description: description,
	}

	aiConfig.Playlists = append(aiConfig.Playlists, aiPlaylist)

	// Salva configurazione
	err = terminal.SaveAIConfig(aiConfig)
	if err != nil {
		return fmt.Errorf("errore nel salvataggio della configurazione AI: %v", err)
	}

	fmt.Printf("✅ Playlist '%s' aggiunta alla configurazione AI\n", targetPlaylist.Name)
	return nil
}

// HandleAIRemove rimuove una playlist dalla configurazione AI
func HandleAIRemove(playlistID string) error {
	aiConfig, err := terminal.LoadAIConfig()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione AI: %v", err)
	}

	// Trova e rimuovi la playlist
	found := false
	var updatedPlaylists []terminal.AIPlaylist
	for _, p := range aiConfig.Playlists {
		if p.ID == playlistID {
			found = true
			fmt.Printf("✅ Playlist '%s' rimossa dalla configurazione AI\n", p.Name)
		} else {
			updatedPlaylists = append(updatedPlaylists, p)
		}
	}

	if !found {
		return fmt.Errorf("playlist con ID '%s' non trovata nella configurazione AI", playlistID)
	}

	aiConfig.Playlists = updatedPlaylists

	// Salva configurazione
	err = terminal.SaveAIConfig(aiConfig)
	if err != nil {
		return fmt.Errorf("errore nel salvataggio della configurazione AI: %v", err)
	}

	return nil
}

// HandleAIUpdate aggiorna la descrizione di una playlist AI
func HandleAIUpdate(playlistID, description string) error {
	aiConfig, err := terminal.LoadAIConfig()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione AI: %v", err)
	}

	// Trova e aggiorna la playlist
	found := false
	for i, p := range aiConfig.Playlists {
		if p.ID == playlistID {
			aiConfig.Playlists[i].Description = description
			found = true
			fmt.Printf("✅ Descrizione aggiornata per '%s'\n", p.Name)
			break
		}
	}

	if !found {
		return fmt.Errorf("playlist con ID '%s' non trovata nella configurazione AI", playlistID)
	}

	// Salva configurazione
	err = terminal.SaveAIConfig(aiConfig)
	if err != nil {
		return fmt.Errorf("errore nel salvataggio della configurazione AI: %v", err)
	}

	return nil
}

// HandleAISort smista una playlist con AI
func HandleAISort(sourcePlaylistID string, skipConfirm bool) error {
	if !skipConfirm {
		fmt.Printf("⚠️  Questa operazione sposterà le tracce dalla playlist %s nelle playlist configurate.\n", sourcePlaylistID)
		fmt.Print("   Vuoi continuare? (s/n): ")
		var confirm string
		fmt.Scanln(&confirm)
		if confirm != "s" && confirm != "S" {
			fmt.Println("Operazione annullata.")
			return nil
		}
	}
	fmt.Printf("🤖 Smistamento della playlist %s con AI...\n", sourcePlaylistID)
	return terminal.AISortPlaylist(sourcePlaylistID)
}

// SuggestOptions holds options for the suggest command
type SuggestOptions struct {
	Count       int
	JSONOutput  bool
	Interactive bool
}

// SuggestionWithSpotify extends SuggestedSong with Spotify metadata
type SuggestionWithSpotify struct {
	gemini.SuggestedSong
	SpotifyID  string
	SpotifyURL string
	Found      bool
}

// HandleAISuggest suggerisce canzoni per una playlist
func HandleAISuggest(playlistID string, opts SuggestOptions) error {
	if !spotify.IsAuthenticated() {
		return fmt.Errorf("non sei autenticato a Spotify")
	}

	appConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione: %w", err)
	}

	// Load AI config to get playlist info
	aiConfig, err := terminal.LoadAIConfig()
	if err != nil {
		return fmt.Errorf("errore nel caricamento della configurazione AI: %w", err)
	}

	// Find the playlist in config
	var targetPlaylist *terminal.AIPlaylist
	for _, p := range aiConfig.Playlists {
		if p.ID == playlistID {
			targetPlaylist = &p
			break
		}
	}

	if targetPlaylist == nil {
		return fmt.Errorf("playlist con ID '%s' non trovata nella configurazione AI", playlistID)
	}

	// Get sample tracks from the playlist
	tracks, err := spotify.GetTracks(api.ID(playlistID))
	if err != nil {
		return fmt.Errorf("errore nel recupero delle tracce: %w", err)
	}

	// Convert to TrackInfo for the prompt (use up to 10 samples)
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
	ctx := context.Background()
	geminiClient, err := gemini.NewClient(ctx, appConfig.GeminiAPIKey)
	if err != nil {
		return fmt.Errorf("errore nell'inizializzazione del client Gemini: %w", err)
	}

	// Get suggestions
	suggestions, err := geminiClient.SuggestSongs(ctx, targetPlaylist.Name, targetPlaylist.Description, sampleTracks, opts.Count)
	if err != nil {
		return fmt.Errorf("errore nel generare i suggerimenti: %w", err)
	}

	// Search each suggestion on Spotify
	results := make([]SuggestionWithSpotify, 0, len(suggestions))
	for _, s := range suggestions {
		result := SuggestionWithSpotify{SuggestedSong: s}
		track, err := spotify.SearchTrackOnSpotify(s.Title, s.Artist)
		if err == nil && track != nil {
			result.SpotifyID = string(track.ID)
			result.SpotifyURL = string(track.ExternalURLs["spotify"])
			result.Found = true
		}
		results = append(results, result)
	}

	// Output
	if opts.JSONOutput {
		return outputSuggestionsJSON(results)
	}

	return outputSuggestionsTable(results, targetPlaylist.Name, opts.Interactive)
}

func outputSuggestionsJSON(results []SuggestionWithSpotify) error {
	output := make([]map[string]interface{}, 0, len(results))
	for _, r := range results {
		item := map[string]interface{}{
			"title":  r.Title,
			"artist": r.Artist,
			"reason": r.Reason,
			"found":  r.Found,
		}
		if r.Found {
			item["spotify_id"] = r.SpotifyID
			item["spotify_url"] = r.SpotifyURL
		}
		output = append(output, item)
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func outputSuggestionsTable(results []SuggestionWithSpotify, playlistName string, interactive bool) error {
	fmt.Printf("\n🎵 Suggerimenti per '%s':\n", playlistName)
	fmt.Println("================================")

	for i, r := range results {
		status := "❌ Non trovato"
		if r.Found {
			status = "✅ Spotify"
		}
		fmt.Printf("%d. %s - %s    [%s]\n", i+1, r.Artist, r.Title, status)
		fmt.Printf("   💡 %s\n", r.Reason)
	}

	if !interactive {
		fmt.Println("\nUsa --interactive per selezionare e creare una playlist.")
		return nil
	}

	return interactiveSuggestionFlow(results, playlistName)
}

func interactiveSuggestionFlow(results []SuggestionWithSpotify, playlistName string) error {
	var selected []int

	for {
		fmt.Println("\nSeleziona brani da aggiungere:")
		fmt.Println("  Numeri: 1,2,3    Range: 1-5    Tutti: all")
		fmt.Println("  Altri suggerimenti: more        Fine: done")
		fmt.Print("> ")

		var input string
		fmt.Scanln(&input)
		input = strings.TrimSpace(input)

		switch strings.ToLower(input) {
		case "done":
			goto DONE
		case "all":
			for i := range results {
				selected = append(selected, i)
			}
			goto DONE
		case "more":
			fmt.Println("⚠️  Funzionalità 'more' non ancora implementata. Usa --count per ottenere più suggerimenti.")
			continue
		default:
			indices, err := parseSelection(input, len(results))
			if err != nil {
				fmt.Printf("❌ Input non valido: %v\n", err)
				continue
			}
			selected = append(selected, indices...)
		}
	}

DONE:
	if len(selected) == 0 {
		fmt.Println("Nessun brano selezionato.")
		return nil
	}

	// Deduplicate
	seen := make(map[int]bool)
	var uniqueSelected []int
	for _, idx := range selected {
		if !seen[idx] {
			seen[idx] = true
			uniqueSelected = append(uniqueSelected, idx)
		}
	}

	// Collect Spotify IDs
	var trackIDs []api.ID
	for _, idx := range uniqueSelected {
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
		newPlaylistName = "Suggerimenti"
	}

	// Create playlist
	playlist, err := spotify.CreatePlaylist(newPlaylistName, trackIDs)
	if err != nil {
		return fmt.Errorf("errore nella creazione della playlist: %w", err)
	}

	fmt.Printf("\n✅ Playlist '%s' creata con %d brani!\n", playlist.Name, len(trackIDs))
	return nil
}

func parseSelection(input string, max int) ([]int, error) {
	var result []int

	parts := strings.Split(input, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)

		// Check for range (e.g., "1-5")
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				return nil, fmt.Errorf("formato range non valido: %s", part)
			}
			start, err := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
			if err != nil {
				return nil, fmt.Errorf("numero non valido: %s", rangeParts[0])
			}
			end, err := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
			if err != nil {
				return nil, fmt.Errorf("numero non valido: %s", rangeParts[1])
			}
			if start < 1 || end > max || start > end {
				return nil, fmt.Errorf("range %d-%d non valido (1-%d)", start, end, max)
			}
			for i := start; i <= end; i++ {
				result = append(result, i-1) // Convert to 0-based
			}
		} else {
			num, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("numero non valido: %s", part)
			}
			if num < 1 || num > max {
				return nil, fmt.Errorf("numero %d non valido (1-%d)", num, max)
			}
			result = append(result, num-1) // Convert to 0-based
		}
	}

	return result, nil
}
