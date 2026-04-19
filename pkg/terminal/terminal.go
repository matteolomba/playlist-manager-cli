package terminal

import (
	"encoding/json"
	"fmt"
	"os"
	"playlist-manager/internal/spotify"
	"playlist-manager/pkg/utils"
	"time"

	"github.com/savioxavier/termlink"
	api "github.com/zmb3/spotify/v2"

	log "playlist-manager/pkg/logger"
)

var currentUserID string

const VERSION = "0.5.0"

var menuOptions = []string{
	"Visualizza le playlist del tuo account",
	"Visualizza i brani di una playlist del tuo account",
	"Salva una playlist (Backup)",
	"Salva tutte le playlist (Backup)",
	"Carica una playlist (Restore)",
	"Visualizza e gestisci le playlist collegate",
	"Riautenticati (cancella credenziali e rifai login)",
	"Gestisci AI (configurazione e smistamento)",
}

var menuEmojis = []string{"📋", "🎵", "💾", "📁", "🔄", "🔗", "🔑", "🤖"}

func Display() error {
	log.Info("Avvio di Playlist Manager", "version", VERSION)

	if err := spotify.Auth(); err != nil {
		log.Error("Errore durante l'autenticazione Spotify", "error", err)
		return fmt.Errorf("autenticazione fallita: %w", err)
	}
	log.Info("Autenticazione Spotify completata con successo")

	utils.ClearTerminal()

	for {
		displayMainMenu()

		selection, err := readMenuSelection()
		if err != nil {
			return fmt.Errorf("lettura selezione menu: %w", err)
		}

		if err := handleMenuSelection(selection); err != nil {
			if err == errUserExit {
				return nil
			}
			return err
		}

		utils.ClearTerminal()
	}
}

var errUserExit = fmt.Errorf("utente ha scelto di uscire")

func displayMainMenu() {
	fmt.Println("========================================================")
	fmt.Println("🎧 Playlist Manager " + VERSION + " 🎧\n✨ Sviluppato da " + termlink.ColorLink("Matteo Lombardi", "https://github.com/matteolomba", "italic yellow") + " ✨")
	fmt.Println("========================================================")
	displayAuthStatus()
	fmt.Println("========================================================")
	fmt.Println("🏠 -> Menù Principale <- 🏠")
	fmt.Println("========================================================")
	fmt.Println("🚪 0. Esci")

	for index, option := range menuOptions {
		fmt.Printf("%s %d. %s\n", menuEmojis[index], index+1, option)
	}

	fmt.Println("========================================================")
	fmt.Print("❓ Cosa vuoi fare? ")
}

func readMenuSelection() (int, error) {
	var selection int
	_, err := fmt.Scan(&selection)
	fmt.Println()
	return selection, err
}

func handleMenuSelection(selection int) error {
	switch selection {
	case 0:
		return handleExit()
	case 1:
		return handleListPlaylists()
	case 2:
		return handleViewPlaylistTracks()
	case 3:
		return handleBackupSinglePlaylist()
	case 4:
		return handleBackupAllPlaylists()
	case 5:
		return handleRestorePlaylist()
	case 6:
		return handleLinkedPlaylists()
	case 7:
		return handleReauthenticate()
	case 8:
		return handleAIManagement()
	default:
		log.Warn("Scelta menu non valida", "selection", selection, "userID", currentUserID)
		fmt.Println("❌ Selezione non valida o non ancora implementata")
		return nil
	}
}

func handleExit() error {
	log.Info("L'utente ha scelto di uscire dall'applicazione", "userID", currentUserID)
	fmt.Println("👋 Ciao! Esco dall'applicazione...")
	return errUserExit
}

func handleListPlaylists() error {
	utils.ClearTerminal()
	log.Info("L'utente ha richiesto la visualizzazione delle playlist", "userID", currentUserID)

	playlists, err := spotify.GetPlaylists()
	if err != nil {
		log.Error("Errore nel recupero delle playlist", "error", err, "userID", currentUserID)
		return fmt.Errorf("recupero playlist: %w", err)
	}

	log.Info("Playlist recuperate con successo", "count", len(playlists), "userID", currentUserID)
	displayPlaylistList(playlists)
	waitForEnter()
	return nil
}

func displayPlaylistList(playlists []api.SimplePlaylist) {
	fmt.Println("\n🎼 Le tue playlist:")
	fmt.Println("==================")
	for index, playlist := range playlists {
		fmt.Printf("🎵 %d. %s - %s\n", index+1, playlist.Name, playlist.ID)
	}
}

func handleViewPlaylistTracks() error {
	utils.ClearTerminal()
	log.Info("L'utente ha richiesto la visualizzazione dei brani di una playlist", "userID", currentUserID)

	playlists, err := spotify.GetPlaylists()
	if err != nil {
		log.Error("Errore nel recupero delle playlist per la visualizzazione dei brani", "error", err, "userID", currentUserID)
		return fmt.Errorf("recupero playlist: %w", err)
	}

	selectedPlaylist, shouldContinue, err := promptPlaylistSelection(playlists, "visualizzare i brani")
	if err != nil {
		return err
	}
	if !shouldContinue {
		return nil
	}

	utils.ClearTerminal()
	log.Info("Playlist selezionata per visualizzazione brani", "playlistName", selectedPlaylist.Name, "playlistID", selectedPlaylist.ID, "userID", currentUserID)

	tracks, err := spotify.GetTracks(selectedPlaylist.ID)
	if err != nil {
		log.Error("Errore nel recupero dei brani della playlist", "error", err, "playlistName", selectedPlaylist.Name, "playlistID", selectedPlaylist.ID, "userID", currentUserID)
		return fmt.Errorf("recupero brani: %w", err)
	}

	log.Info("Brani recuperati con successo", "trackCount", len(tracks), "playlistName", selectedPlaylist.Name, "userID", currentUserID)
	displayTrackList(tracks, selectedPlaylist.Name)
	waitForEnter()
	return nil
}

func displayTrackList(tracks []api.PlaylistItem, playlistName string) {
	fmt.Printf("\n🎵 Brani della playlist '%s':\n", playlistName)
	fmt.Println("=======================================")

	for index, item := range tracks {
		if item.Track.Track.ID == "" {
			fmt.Printf("⚠️ %d. Brano non disponibile (potrebbe essere un podcast)\n", index+1)
			log.Warn("Brano non disponibile, potrebbe essere un podcast", "index", index)
			continue
		}

		artistNames := extractArtistNames(item.Track.Track.Artists)
		fmt.Printf("🎶 %d. %s di %s\n", index+1, item.Track.Track.Name, artistNames)
	}
}

func extractArtistNames(artists []api.SimpleArtist) string {
	if len(artists) == 0 {
		return "Artista sconosciuto"
	}

	result := artists[0].Name
	for index := 1; index < len(artists); index++ {
		result += ", " + artists[index].Name
	}
	return result
}

func handleBackupSinglePlaylist() error {
	utils.ClearTerminal()
	log.Info("L'utente ha richiesto il backup di una singola playlist", "userID", currentUserID)

	playlists, err := spotify.GetPlaylists()
	if err != nil {
		log.Error("Errore nel recupero delle playlist per backup", "error", err, "userID", currentUserID)
		return fmt.Errorf("recupero playlist: %w", err)
	}

	selectedPlaylist, shouldContinue, err := promptPlaylistSelection(playlists, "fare il backup")
	if err != nil {
		return err
	}
	if !shouldContinue {
		log.Info("Utente ha annullato il backup", "userID", currentUserID)
		return nil
	}

	utils.ClearTerminal()
	log.Info("Inizio backup playlist", "playlistName", selectedPlaylist.Name, "playlistID", selectedPlaylist.ID, "userID", currentUserID)

	backupDir, err := savePlaylistWithAnimation(selectedPlaylist, currentUserID)
	if err != nil {
		log.Error("Errore durante il backup", "error", err, "playlistName", selectedPlaylist.Name, "playlistID", selectedPlaylist.ID)
		return fmt.Errorf("backup playlist: %w", err)
	}

	log.Info("Backup completato", "playlistName", selectedPlaylist.Name, "backupDir", backupDir)
	fmt.Println("✅ Playlist salvata in:", backupDir)
	waitForEnter()
	return nil
}

func handleBackupAllPlaylists() error {
	utils.ClearTerminal()
	log.Info("L'utente ha richiesto il backup di tutte le playlist personali", "userID", currentUserID)

	playlists, err := spotify.GetPlaylists()
	if err != nil {
		log.Error("Errore nel recupero delle playlist", "error", err, "userID", currentUserID)
		return fmt.Errorf("recupero playlist: %w", err)
	}

	personalPlaylists := filterPersonalPlaylists(playlists, currentUserID)
	log.Info("Playlist personali trovate", "count", len(personalPlaylists), "userID", currentUserID)

	today := time.Now().Format("2006-01-02")
	backupPath := fmt.Sprintf("data/backup/%s/%s/", currentUserID, today)
	fmt.Printf("💾 Verranno salvate %d playlist personali in:\n📂 %s\n\n", len(personalPlaylists), backupPath)
	fmt.Println("⏳ Avvio backup...")

	savedCount, err := backupMultiplePlaylists(personalPlaylists)
	if err != nil {
		return err
	}

	log.Info("Backup multiplo completato", "totalSaved", savedCount, "userID", currentUserID)
	fmt.Printf("✅ Backup completato! Salvate %d playlist personali.\n\n", savedCount)
	waitForEnter()
	return nil
}

func filterPersonalPlaylists(playlists []api.SimplePlaylist, ownerID string) []api.SimplePlaylist {
	var personal []api.SimplePlaylist
	for _, playlist := range playlists {
		if playlist.Owner.ID == ownerID {
			personal = append(personal, playlist)
		}
	}
	return personal
}

func backupMultiplePlaylists(playlists []api.SimplePlaylist) (int, error) {
	savedCount := 0
	for _, playlist := range playlists {
		log.Info("Inizio backup playlist", "playlistName", playlist.Name, "playlistID", playlist.ID, "userID", currentUserID)

		if _, err := spotify.SavePlaylistAsJSON(playlist, currentUserID); err != nil {
			log.Error("Errore durante il backup", "error", err, "playlistName", playlist.Name, "playlistID", playlist.ID)
			return savedCount, fmt.Errorf("backup playlist %s: %w", playlist.Name, err)
		}

		savedCount++
		log.Info("Backup playlist completato", "playlistName", playlist.Name, "playlistID", playlist.ID)
	}
	return savedCount, nil
}

func handleRestorePlaylist() error {
	utils.ClearTerminal()
	log.Info("L'utente ha richiesto il ripristino di una playlist", "userID", currentUserID)

	backupDir, isPersonal, shouldContinue, err := promptBackupSourceSelection()
	if err != nil {
		return err
	}
	if !shouldContinue {
		return nil
	}

	if err := verifyBackupDirectory(backupDir, isPersonal); err != nil {
		fmt.Println("❌", err)
		waitForEnter()
		return nil
	}

	selectedDate, shouldContinue, err := promptDateSelection(backupDir, isPersonal)
	if err != nil {
		return err
	}
	if !shouldContinue {
		return nil
	}

	playlistDir := backupDir + "/" + selectedDate
	playlistFile, shouldContinue, err := promptPlaylistFileSelection(playlistDir, selectedDate)
	if err != nil {
		return err
	}
	if !shouldContinue {
		return nil
	}

	playlist, err := loadPlaylistFromFile(playlistDir + "/" + playlistFile)
	if err != nil {
		return fmt.Errorf("caricamento playlist: %w", err)
	}

	targetPlaylist, shouldContinue, err := promptTargetPlaylistSelection(playlist.Name)
	if err != nil {
		return err
	}
	if !shouldContinue {
		return nil
	}

	return executePlaylistRestore(playlist, targetPlaylist)
}

func promptBackupSourceSelection() (string, bool, bool, error) {
	fmt.Println("\n🔄 Che playlist vuoi ripristinare?")
	fmt.Println("=====================================")
	fmt.Println("👤 1. Una delle mie personali")
	fmt.Println("👥 2. Una di un altro utente")
	fmt.Println("🔙 0. Torna al menu")
	fmt.Print("\n❓ Scelta: ")

	var choice int
	if _, err := fmt.Scan(&choice); err != nil {
		log.Error("Errore nella lettura della scelta", "error", err, "userID", currentUserID)
		return "", false, false, fmt.Errorf("lettura scelta: %w", err)
	}

	switch choice {
	case 0:
		log.Info("Utente ha annullato il ripristino", "userID", currentUserID)
		return "", false, false, nil
	case 1:
		utils.ClearTerminal()
		log.Info("Scelta ripristino playlist personale", "userID", currentUserID)
		return "data/backup/" + currentUserID, true, true, nil
	case 2:
		utils.ClearTerminal()
		log.Info("Scelta ripristino playlist altro utente", "userID", currentUserID)
		return "data/backup/" + currentUserID + "/altre", false, true, nil
	default:
		log.Warn("Scelta non valida", "choice", choice, "userID", currentUserID)
		fmt.Println("❌ Scelta non valida")
		waitForEnter()
		return "", false, false, nil
	}
}

func verifyBackupDirectory(backupDir string, isPersonal bool) error {
	if _, err := os.Stat(backupDir); os.IsNotExist(err) {
		log.Warn("Nessun backup trovato", "userID", currentUserID, "backupDir", backupDir, "isPersonal", isPersonal)
		if isPersonal {
			return fmt.Errorf("nessun backup di tue playlist trovato")
		}
		return fmt.Errorf("nessun backup di playlist di altri trovato")
	}
	return nil
}

func promptDateSelection(backupDir string, isPersonal bool) (string, bool, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		log.Error("Errore nella lettura delle cartelle di backup", "error", err, "backupDir", backupDir)
		return "", false, fmt.Errorf("lettura cartelle backup: %w", err)
	}

	validDirs := filterDateDirectories(entries, isPersonal)
	if len(validDirs) == 0 {
		log.Warn("Nessuna cartella di backup valida", "userID", currentUserID)
		fmt.Println("❌ Nessuna cartella di backup valida trovata.")
		waitForEnter()
		return "", false, nil
	}

	log.Info("Cartelle di backup trovate", "count", len(validDirs), "userID", currentUserID)
	displayDateSelectionMenu(validDirs)

	selection, err := readSelection("📅 Inserisci il numero della data: ")
	if err != nil {
		return "", false, err
	}
	if selection == 0 {
		log.Info("Utente ha annullato selezione data", "userID", currentUserID)
		return "", false, nil
	}
	if selection < 1 || selection > len(validDirs) {
		log.Warn("Selezione data non valida", "selection", selection, "max", len(validDirs))
		fmt.Println("❌ Selezione non valida")
		waitForEnter()
		return "", false, nil
	}

	return validDirs[selection-1].Name(), true, nil
}

func filterDateDirectories(entries []os.DirEntry, isPersonal bool) []os.DirEntry {
	var valid []os.DirEntry
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if isPersonal && entry.Name() == "altre" {
			continue
		}
		valid = append(valid, entry)
	}
	return valid
}

func displayDateSelectionMenu(directories []os.DirEntry) {
	fmt.Println("\n📅 Seleziona da quale data ripristinare:")
	fmt.Println("=====================================")
	for index, dir := range directories {
		fmt.Printf("📆 %d. %s\n", index+1, dir.Name())
	}
	fmt.Println("🔙 0. Torna al menu")
}

func promptPlaylistFileSelection(playlistDir string, selectedDate string) (string, bool, error) {
	files, err := os.ReadDir(playlistDir)
	if err != nil {
		return "", false, fmt.Errorf("lettura file playlist: %w", err)
	}

	validFiles, err := loadValidPlaylistFiles(playlistDir, files)
	if err != nil {
		return "", false, err
	}
	if len(validFiles) == 0 {
		fmt.Printf("❌ Nessun file di backup valido trovato per la data %s.\n", selectedDate)
		waitForEnter()
		return "", false, nil
	}

	displayPlaylistFileSelectionMenu(validFiles, selectedDate)

	selection, err := readSelection("🔄 Inserisci il numero della playlist da caricare: ")
	if err != nil {
		return "", false, err
	}
	if selection == 0 {
		return "", false, nil
	}
	if selection < 1 || selection > len(validFiles) {
		fmt.Println("❌ Selezione non valida")
		waitForEnter()
		return "", false, nil
	}

	return validFiles[selection-1].Name(), true, nil
}

type playlistFileInfo struct {
	entry os.DirEntry
	name  string
}

func loadValidPlaylistFiles(playlistDir string, files []os.DirEntry) ([]os.DirEntry, error) {
	var valid []os.DirEntry

	for _, file := range files {
		if file.IsDir() || !isJSONFile(file.Name()) {
			continue
		}

		playlist, err := loadPlaylistFromFile(playlistDir + "/" + file.Name())
		if err != nil {
			log.Warn("File playlist non valido", "file", file.Name(), "error", err)
			continue
		}

		fmt.Printf("🎵 %d. %s (%s)\n", len(valid)+1, playlist.Name, file.Name())
		valid = append(valid, file)
	}

	return valid, nil
}

func isJSONFile(filename string) bool {
	return len(filename) > 5 && filename[len(filename)-5:] == ".json"
}

func loadPlaylistFromFile(filepath string) (spotify.Playlist, error) {
	var playlist spotify.Playlist

	data, err := os.ReadFile(filepath)
	if err != nil {
		return playlist, fmt.Errorf("lettura file: %w", err)
	}

	if err := json.Unmarshal(data, &playlist); err != nil {
		return playlist, fmt.Errorf("parsing JSON: %w", err)
	}

	return playlist, nil
}

func displayPlaylistFileSelectionMenu(files []os.DirEntry, selectedDate string) {
	fmt.Printf("\n🎵 Playlist salvate il %s:\n", selectedDate)
	fmt.Println("=======================================")
	fmt.Println("🔙 0. Torna al menu")
}

func promptTargetPlaylistSelection(playlistName string) (api.SimplePlaylist, bool, error) {
	playlists, err := spotify.GetPlaylists()
	if err != nil {
		return api.SimplePlaylist{}, false, fmt.Errorf("recupero playlist: %w", err)
	}

	fmt.Printf("\n🎯 Seleziona la playlist di destinazione per '%s':\n", playlistName)
	fmt.Println("======================================================")
	for index, playlist := range playlists {
		fmt.Printf("🎵 %d. %s - %s\n", index+1, playlist.Name, playlist.ID)
	}
	fmt.Println("🔙 0. Annulla")

	selection, err := readSelection("📥 Inserisci il numero della playlist in cui caricare i brani: ")
	if err != nil {
		return api.SimplePlaylist{}, false, err
	}
	if selection == 0 {
		log.Info("Utente ha annullato selezione destinazione", "userID", currentUserID)
		return api.SimplePlaylist{}, false, nil
	}
	if selection < 1 || selection > len(playlists) {
		fmt.Println("❌ Selezione non valida")
		waitForEnter()
		return api.SimplePlaylist{}, false, nil
	}

	return playlists[selection-1], true, nil
}

func executePlaylistRestore(playlist spotify.Playlist, targetPlaylist api.SimplePlaylist) error {
	utils.ClearTerminal()
	fmt.Printf("⏳ Ripristino di '%s' in corso...\n", playlist.Name)

	if err := spotify.AddTracksToPlaylist(playlist.TrackIDs, targetPlaylist.ID); err != nil {
		return fmt.Errorf("ripristino playlist: %w", err)
	}

	fmt.Printf("✅ Playlist '%s' caricata con successo in '%s'!\n", playlist.Name, targetPlaylist.Name)
	waitForEnter()
	return nil
}

func handleLinkedPlaylists() error {
	utils.ClearTerminal()
	log.Info("L'utente ha richiesto la gestione delle playlist collegate", "userID", currentUserID)

	if err := LinkedMenu(); err != nil {
		log.Error("Errore nella gestione delle playlist collegate", "error", err, "userID", currentUserID)
		return fmt.Errorf("gestione playlist collegate: %w", err)
	}
	return nil
}

func handleReauthenticate() error {
	utils.ClearTerminal()
	log.Info("L'utente ha richiesto la riautenticazione", "userID", currentUserID)
	fmt.Println("🔑 Riautenticazione in corso...")
	fmt.Println("===============================")

	if err := clearExistingCredentials(); err != nil {
		fmt.Println("⚠️ Errore nella rimozione delle credenziali:", err)
		fmt.Println("🔄 Procedo comunque con la riautenticazione...")
	}

	fmt.Println("🔐 Avvio nuova autenticazione...")
	if err := spotify.Auth(); err != nil {
		log.Error("Errore durante la riautenticazione", "error", err, "userID", currentUserID)
		fmt.Println("❌ Errore nella riautenticazione:", err)
	} else {
		log.Info("Riautenticazione completata", "userID", currentUserID)
		fmt.Println("✅ Riautenticazione completata con successo!")
	}

	waitForEnter()
	return nil
}

func clearExistingCredentials() error {
	authDir := "data/auth"

	if _, err := os.Stat(authDir); os.IsNotExist(err) {
		log.Info("Nessuna credenziale esistente da rimuovere", "authDir", authDir)
		return nil
	}

	log.Info("Rimozione credenziali esistenti", "authDir", authDir)
	fmt.Println("🗑️ Rimozione credenziali esistenti...")

	if err := os.RemoveAll(authDir); err != nil {
		log.Error("Errore nella rimozione delle credenziali", "error", err, "authDir", authDir)
		return err
	}

	log.Info("Credenziali rimosse con successo", "authDir", authDir)
	fmt.Println("✅ Credenziali rimosse con successo")
	return nil
}

func handleAIManagement() error {
	utils.ClearTerminal()
	log.Info("L'utente ha richiesto la gestione AI", "userID", currentUserID)

	if err := AIMenu(); err != nil {
		log.Error("Errore nella gestione AI", "error", err, "userID", currentUserID)
		return fmt.Errorf("gestione AI: %w", err)
	}
	return nil
}

func displayAuthStatus() {
	fmt.Print("🔐 Autenticato: ")
	if !spotify.IsAuthenticated() {
		log.Warn("Utente non autenticato")
		fmt.Println("❌")
		return
	}

	fmt.Println("✅")
	loadAndDisplayUserID()
}

func loadAndDisplayUserID() {
	if currentUserID != "" {
		fmt.Println("👤 Utente:", currentUserID)
		return
	}

	userID, err := spotify.GetUserID()
	if err != nil {
		log.Error("Errore nel recupero dell'ID utente", "error", err)
		return
	}

	currentUserID = userID
	log.Info("UserID recuperato con successo", "userID", currentUserID)
	fmt.Println("👤 Utente:", currentUserID)
}

func promptPlaylistSelection(playlists []api.SimplePlaylist, action string) (api.SimplePlaylist, bool, error) {
	fmt.Printf("\n🎼 Seleziona una playlist da %s:\n", action)
	fmt.Println("=========================")
	for index, playlist := range playlists {
		fmt.Printf("🎵 %d. %s - %s\n", index+1, playlist.Name, playlist.ID)
	}
	fmt.Println("🔙 0. Annulla")
	fmt.Printf("\n🔍 Inserisci il numero della playlist: ")

	selection, err := readSelection("")
	if err != nil {
		log.Error("Errore nella lettura della selezione", "error", err, "action", action)
		return api.SimplePlaylist{}, false, fmt.Errorf("lettura selezione: %w", err)
	}

	if selection == 0 {
		log.Info("Utente ha annullato la selezione", "action", action)
		return api.SimplePlaylist{}, false, nil
	}

	if selection < 1 || selection > len(playlists) {
		log.Warn("Selezione non valida", "selection", selection, "max", len(playlists), "action", action)
		fmt.Println("❌ Selezione non valida")
		waitForEnter()
		return api.SimplePlaylist{}, false, nil
	}

	return playlists[selection-1], true, nil
}

func readSelection(prompt string) (int, error) {
	if prompt != "" {
		fmt.Print(prompt)
	}
	var selection int
	_, err := fmt.Scan(&selection)
	return selection, err
}

func waitForEnter() {
	fmt.Printf("\n⏎ Premi invio per tornare al menu...")
	fmt.Scanf("\n\n")
}

func savePlaylistWithAnimation(playlist api.SimplePlaylist, userID string) (string, error) {
	log.Info("Inizio salvataggio playlist", "playlistName", playlist.Name, "playlistID", playlist.ID, "userID", userID)
	fmt.Printf("💾 Salvataggio di '%s' in corso ", playlist.Name)

	done := make(chan string)
	errChan := make(chan error)

	go func() {
		backupDir, err := spotify.SavePlaylistAsJSON(playlist, userID)
		if err != nil {
			errChan <- err
			return
		}
		done <- backupDir
	}()

	return waitForSaveCompletion(playlist, done, errChan)
}

func waitForSaveCompletion(playlist api.SimplePlaylist, done chan string, errChan chan error) (string, error) {
	spinChars := []string{"|", "/", "-", "\\"}
	spinIndex := 0

	for {
		select {
		case backupDir := <-done:
			fmt.Printf("\n✅ Playlist '%s' salvata come %s.json\n\n", playlist.Name, string(playlist.ID))
			return backupDir, nil
		case err := <-errChan:
			fmt.Printf("\n❌ Errore nel salvataggio della playlist '%s': %v\n\n", playlist.Name, err)
			return "", err
		default:
			fmt.Printf("%s", spinChars[spinIndex%4])
			spinIndex++
			time.Sleep(200 * time.Millisecond)
			fmt.Print("\b")
		}
	}
}
