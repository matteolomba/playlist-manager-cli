package cmd

import (
	"fmt"
	"playlist-manager/internal/spotify"
	"playlist-manager/pkg/terminal"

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
func HandleAISort(sourcePlaylistID string) error {
	fmt.Printf("🤖 Smistamento della playlist %s con AI...\n", sourcePlaylistID)
	return terminal.AISortPlaylist(sourcePlaylistID)
}
