package terminal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"playlist-manager/internal/spotify"
	"playlist-manager/pkg/utils"
	"strings"

	"github.com/savioxavier/termlink"
	spotifyapi "github.com/zmb3/spotify/v2"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	log "playlist-manager/pkg/logger"
)

const (
	playlistsDir       = "data/playlists"
	filePermissions    = 0644
	minOriginPlaylists = 2
)

func getTrackDetails(trackIDs []spotifyapi.ID) ([]TrackDetails, error) {
	if len(trackIDs) == 0 {
		return []TrackDetails{}, nil
	}

	spotifyTracks, err := spotify.GetTrackDetails(trackIDs)
	if err != nil {
		log.Warn("failed_to_fetch_track_details", map[string]interface{}{
			"error": err.Error(),
		})
		return buildFallbackTrackDetails(trackIDs), nil
	}

	return buildTrackDetailsFromSpotify(spotifyTracks), nil
}

func buildFallbackTrackDetails(trackIDs []spotifyapi.ID) []TrackDetails {
	details := make([]TrackDetails, len(trackIDs))
	for i, id := range trackIDs {
		details[i] = TrackDetails{
			ID:     string(id),
			Name:   string(id),
			Artist: "Informazioni non disponibili",
		}
	}
	return details
}

func buildTrackDetailsFromSpotify(tracks []*spotifyapi.FullTrack) []TrackDetails {
	var details []TrackDetails
	for _, track := range tracks {
		if track == nil {
			continue
		}

		artistNames := buildArtistNamesList(track.Artists)
		details = append(details, TrackDetails{
			ID:     string(track.ID),
			Name:   fmt.Sprintf("%s di %s", track.Name, joinArtists(artistNames)),
			Artist: joinArtists(artistNames),
		})
	}
	return details
}

func buildArtistNamesList(artists []spotifyapi.SimpleArtist) []string {
	names := make([]string, len(artists))
	for i, artist := range artists {
		names[i] = artist.Name
	}
	return names
}

func joinArtists(artists []string) string {
	if len(artists) == 0 {
		return "Artista sconosciuto"
	}
	return strings.Join(artists, ", ")
}

func LinkedMenu() error {
	options := []string{
		"Visualizza le playlist collegate",
		"Aggiungi una playlist collegata",
		"Rimuovi una playlist collegata",
		"Aggiorna le canzoni nelle playlist collegate",
	}
	optionEmojis := []string{"👁️", "➕", "🗑️", "🔄"}

	for {
		displayLinkedMenuHeader()
		displayLinkedMenuOptions(options, optionEmojis)

		selection, err := readMenuSelection()
		if err != nil {
			return fmt.Errorf("failed to read menu selection: %w", err)
		}

		if err := handleLinkedMenuSelection(selection); err != nil {
			return err
		}

		if selection == 0 {
			return nil
		}

		waitForEnter()
		utils.ClearTerminal()
	}
}

func displayLinkedMenuHeader() {
	fmt.Println("========================================================")
	fmt.Println("🎧 Playlist Manager " + VERSION + " 🎧\n✨ Sviluppato da " + termlink.ColorLink("Matteo Lombardi", "https://github.com/matteolomba", "italic yellow") + " ✨")
	fmt.Println("========================================================")
	displayAuthStatus()
	fmt.Println("========================================================")
	fmt.Println("🔗 -> Menù Playlist Collegate <- 🔗")
	fmt.Println("========================================================")
}

func displayLinkedMenuOptions(options []string, emojis []string) {
	fmt.Printf("🔙 0. Torna al menu principale\n")
	for i, option := range options {
		fmt.Printf("%s %d. %s\n", emojis[i], i+1, option)
	}
	fmt.Println("========================================================")
	fmt.Print("❓ Cosa vuoi fare? ")
}

func handleLinkedMenuSelection(selection int) error {
	fmt.Println()

	switch selection {
	case 0:
		fmt.Println("🔙 Ritorno al menu principale...")
		return nil
	case 1:
		utils.ClearTerminal()
		return showLinkedPlaylists()
	case 2:
		utils.ClearTerminal()
		return addLinkedPlaylist()
	case 3:
		utils.ClearTerminal()
		return removeLinkedPlaylist()
	case 4:
		utils.ClearTerminal()
		return updateLinkedPlaylists()
	default:
		fmt.Println("❌ Scelta non valida o non ancora implementata")
		return nil
	}
}

func showLinkedPlaylists() error {
	files, err := os.ReadDir(playlistsDir)
	if err != nil {
		return fmt.Errorf("failed to read playlists directory: %w", err)
	}

	utils.ClearTerminal()
	displayLinkedPlaylistsHeader()

	if len(files) == 0 {
		fmt.Println("🕵️ Nessuna playlist collegata, aggiungine una!")
		return nil
	}

	for i, file := range files {
		linkedPlaylist, err := loadLinkedPlaylist(file.Name())
		if err != nil {
			return err
		}

		displayLinkedPlaylist(linkedPlaylist, i+1, file.Name())

		if i < len(files)-1 {
			fmt.Println("───────────────────────────────────────")
		}
	}

	return nil
}

func displayLinkedPlaylistsHeader() {
	fmt.Println("===========================================")
	fmt.Println("🔗 -> Lista delle Playlist Collegate <- 🔗")
	fmt.Println("===========================================")
}

func loadLinkedPlaylist(filename string) (LinkedPlaylist, error) {
	data, err := os.ReadFile(playlistsDir + "/" + filename)
	if err != nil {
		return LinkedPlaylist{}, fmt.Errorf("failed to read playlist file %s: %w", filename, err)
	}

	var playlist LinkedPlaylist
	if err := json.Unmarshal(data, &playlist); err != nil {
		return LinkedPlaylist{}, fmt.Errorf("failed to parse playlist file %s: %w", filename, err)
	}

	return playlist, nil
}

// LoadLinkedPlaylists loads all linked playlists from the data/playlists directory
func LoadLinkedPlaylists() ([]LinkedPlaylist, error) {
	files, err := os.ReadDir(playlistsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []LinkedPlaylist{}, nil
		}
		return nil, fmt.Errorf("failed to read playlists directory: %w", err)
	}

	var playlists []LinkedPlaylist
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".json") {
			continue
		}
		playlist, err := loadLinkedPlaylist(file.Name())
		if err != nil {
			log.Warn("failed_to_load_linked_playlist", map[string]interface{}{
				"filename": file.Name(),
				"error":    err.Error(),
			})
			continue
		}
		playlists = append(playlists, playlist)
	}

	return playlists, nil
}

// FindLinkedPlaylistByID finds a linked playlist by its ID
func FindLinkedPlaylistByID(id string) (*LinkedPlaylist, error) {
	playlists, err := LoadLinkedPlaylists()
	if err != nil {
		return nil, err
	}

	for _, p := range playlists {
		if p.ID == id {
			return &p, nil
		}
	}

	return nil, fmt.Errorf("linked playlist with ID '%s' not found", id)
}

// SyncLinkedPlaylist synchronizes a linked playlist (add + remove)
func SyncLinkedPlaylist(playlist LinkedPlaylist, addSongs, removeSongs bool) error {
	return processLinkedPlaylist(playlist, addSongs, removeSongs)
}

func displayLinkedPlaylist(playlist LinkedPlaylist, index int, filename string) {
	fmt.Printf("\n🔗 %d. %s\n", index, playlist.Name)
	fmt.Printf("   📄 File: %s\n", filename)
	displayLinkedPlaylistSection("   📥 Origine:", playlist.Origin)
	displayLinkedPlaylistSection("   🎯 Destinazione:", playlist.Destination)
	fmt.Println()
}

func displayLinkedPlaylistSection(label string, playlists []Playlist) {
	fmt.Println(label)
	for _, playlist := range playlists {
		fmt.Printf("      ↪ %s\n", playlist.Name)
	}
}

func addLinkedPlaylist() error {
	utils.ClearTerminal()
	displayAddLinkedPlaylistHeader()

	linkedPlaylist, err := promptForLinkedPlaylistName()
	if err != nil {
		return err
	}

	playlists, err := spotify.GetPlaylists()
	if err != nil {
		return fmt.Errorf("failed to fetch spotify playlists: %w", err)
	}

	linkedPlaylist.Origin, err = selectOriginPlaylists(playlists)
	if err != nil {
		return err
	}

	if len(linkedPlaylist.Origin) == 0 {
		fmt.Println("🚪 Operazione annullata dall'utente")
		return nil
	}

	linkedPlaylist.Destination, err = selectDestinationPlaylists(playlists)
	if err != nil {
		return err
	}

	if len(linkedPlaylist.Destination) == 0 {
		fmt.Println("🚪 Operazione annullata dall'utente")
		return nil
	}

	linkedPlaylist.ID = utils.RandomString(10)

	if err := saveLinkedPlaylist(linkedPlaylist); err != nil {
		return err
	}

	fmt.Printf("Playlist %s salvata come %s/%s.json\n", linkedPlaylist.Name, playlistsDir, linkedPlaylist.ID)
	return nil
}

func displayAddLinkedPlaylistHeader() {
	fmt.Println("==============================================")
	fmt.Println("➕ -> Aggiunta Nuova Playlist Collegata <- ➕")
	fmt.Println("==============================================")
	fmt.Println()
}

func promptForLinkedPlaylistName() (LinkedPlaylist, error) {
	fmt.Print("🎵 Che nome vuoi dare al collegamento tra le playlist? ")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if name := scanner.Text(); name != "" {
			return LinkedPlaylist{Name: name}, nil
		}
	}

	return LinkedPlaylist{}, scanner.Err()
}

func selectOriginPlaylists(playlists []spotifyapi.SimplePlaylist) ([]Playlist, error) {
	return selectPlaylistsForLinked(playlists, "origine", true)
}

func selectDestinationPlaylists(playlists []spotifyapi.SimplePlaylist) ([]Playlist, error) {
	return selectPlaylistsForLinked(playlists, "destinazione", false)
}

func selectPlaylistsForLinked(playlists []spotifyapi.SimplePlaylist, selectionType string, requireMultiple bool) ([]Playlist, error) {
	var selected []Playlist

	for {
		utils.ClearTerminal()
		displayPlaylistSelectionHeader(selectionType)
		displaySpotifyPlaylistOptions(playlists)

		selection, err := readMenuSelection()
		if err != nil {
			return nil, fmt.Errorf("failed to read selection: %w", err)
		}

		if selection == 0 {
			break
		}

		if selection < 1 || selection > len(playlists) {
			fmt.Println("❌ Selezione non valida")
			continue
		}

		selected = append(selected, Playlist{
			ID:   string(playlists[selection-1].ID),
			Name: playlists[selection-1].Name,
		})

		if !requireMultiple || len(selected) < minOriginPlaylists {
			continue
		}

		if !promptContinueAdding(selectionType) {
			break
		}
	}

	return selected, nil
}

func displayPlaylistSelectionHeader(selectionType string) {
	fmt.Println("==================================================================")
	fmt.Printf("🎯 -> Seleziona la playlist da aggiungere come %s <- 🎯\n", selectionType)
	fmt.Println("==================================================================")
	fmt.Println()
	fmt.Println("🚪 0. Annulla e torna indietro")
}

func displaySpotifyPlaylistOptions(playlists []spotifyapi.SimplePlaylist) {
	for i, playlist := range playlists {
		fmt.Printf("📋 %d. %s - %s\n", i+1, playlist.Name, playlist.ID)
	}
	fmt.Println("==================================================================")
	fmt.Print("⏎ Inserisci il numero della playlist: ")
}

func promptContinueAdding(selectionType string) bool {
	fmt.Printf("❓ Vuoi aggiungere un'altra playlist come %s? (s/n) ", selectionType)

	var response string
	fmt.Scan(&response)

	return response == "s"
}

func saveLinkedPlaylist(playlist LinkedPlaylist) error {
	data, err := json.Marshal(playlist)
	if err != nil {
		return fmt.Errorf("failed to marshal playlist: %w", err)
	}

	filename := fmt.Sprintf("%s/%s.json", playlistsDir, playlist.ID)
	if err := os.WriteFile(filename, data, filePermissions); err != nil {
		return fmt.Errorf("failed to write playlist file: %w", err)
	}

	return nil
}

func removeLinkedPlaylist() error {
	utils.ClearTerminal()
	displayRemoveLinkedPlaylistHeader()

	files, err := os.ReadDir(playlistsDir)
	if err != nil {
		return fmt.Errorf("failed to read playlists directory: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("❌ Nessuna playlist collegata, aggiungine una!")
		return nil
	}

	linkedPlaylists, err := loadAllLinkedPlaylists(files)
	if err != nil {
		return err
	}

	displayLinkedPlaylistsForRemoval(linkedPlaylists)

	selection, err := promptForRemovalSelection(len(files))
	if err != nil {
		return err
	}

	if selection == 0 {
		fmt.Println("🚪 Operazione annullata dall'utente")
		return nil
	}

	if selection < 1 || selection > len(files) {
		fmt.Println("❌ Selezione non valida")
		return nil
	}

	return deleteLinkedPlaylist(files[selection-1].Name())
}

func displayRemoveLinkedPlaylistHeader() {
	fmt.Println("=========================================")
	fmt.Println("🗑️ -> Rimozione Playlist Collegata <- 🗑️")
	fmt.Println("=========================================")
	fmt.Println()
}

func loadAllLinkedPlaylists(files []os.DirEntry) ([]LinkedPlaylist, error) {
	playlists := make([]LinkedPlaylist, len(files))

	for i, file := range files {
		playlist, err := loadLinkedPlaylist(file.Name())
		if err != nil {
			return nil, err
		}
		playlists[i] = playlist
	}

	return playlists, nil
}

func displayLinkedPlaylistsForRemoval(playlists []LinkedPlaylist) {
	fmt.Println("=========================================================")
	fmt.Println("🎯 -> Seleziona la playlist collegata da rimuovere <- 🎯")
	fmt.Println("=========================================================")
	fmt.Println()
	fmt.Println("🚪 0. Annulla e torna indietro")

	for i, playlist := range playlists {
		displayLinkedPlaylist(playlist, i+1, playlist.ID+".json")
	}

	fmt.Println("======================================================")
	fmt.Print("⏎ Inserisci il numero della playlist collegata da rimuovere: ")
}

func promptForRemovalSelection(max int) (int, error) {
	var selection int
	_, err := fmt.Scan(&selection)
	return selection, err
}

func deleteLinkedPlaylist(filename string) error {
	filepath := playlistsDir + "/" + filename

	if err := os.Remove(filepath); err != nil {
		return fmt.Errorf("failed to remove playlist file %s: %w", filename, err)
	}

	fmt.Printf("✅ Playlist %s rimossa con successo\n", filepath)
	return nil
}

func updateLinkedPlaylists() error {
	log.Info("linked_playlists_update_started", nil)

	files, err := os.ReadDir(playlistsDir)
	if err != nil {
		log.Error("failed_to_read_playlists_directory", err, nil)
		return fmt.Errorf("failed to read playlists directory: %w", err)
	}

	if len(files) == 0 {
		utils.ClearTerminal()
		displayUpdateHeader()
		fmt.Println("❌ Nessuna playlist collegata, aggiungine una!")
		log.Warn("no_linked_playlists_found", nil)
		return nil
	}

	operationType, err := promptForUpdateOperationType()
	if err != nil {
		return err
	}

	if operationType == 0 {
		fmt.Println("🚪 Operazione annullata dall'utente")
		return nil
	}

	addSongs := operationType == 1 || operationType == 3
	removeSongs := operationType == 2 || operationType == 3

	log.Info("update_operation_selected", map[string]interface{}{
		"operation_type": operationType,
		"add_songs":      addSongs,
		"remove_songs":   removeSongs,
	})

	linkedPlaylists, err := loadAllLinkedPlaylists(files)
	if err != nil {
		return err
	}

	for _, playlist := range linkedPlaylists {
		if err := processLinkedPlaylist(playlist, addSongs, removeSongs); err != nil {
			return err
		}
	}

	displayUpdateCompletion()
	return nil
}

func displayUpdateHeader() {
	fmt.Println("=============================================")
	fmt.Println("🔄 -> Aggiornamento Playlist Collegate <- 🔄")
	fmt.Println("=============================================")
	fmt.Println()
}

func promptForUpdateOperationType() (int, error) {
	utils.ClearTerminal()
	displayUpdateHeader()

	fmt.Println("🎯 Che tipo di aggiornamento vuoi eseguire?")
	fmt.Println("==========================================")
	fmt.Println("➕ 1. Solo aggiunta canzoni (da origine a destinazione)")
	fmt.Println("🗑️ 2. Solo rimozione canzoni (dalle destinazioni)")
	fmt.Println("🔄 3. Sia aggiungere che rimuovere canzoni")
	fmt.Println("🚪 0. Annulla e torna indietro")
	fmt.Println("==========================================")
	fmt.Print("❓ Cosa vuoi fare? ")

	var operationType int
	_, err := fmt.Scan(&operationType)

	if err != nil {
		return 0, fmt.Errorf("failed to read operation type: %w", err)
	}

	if operationType < 0 || operationType > 3 {
		fmt.Println("❌ Scelta non valida")
		return 0, nil
	}

	return operationType, nil
}

func processLinkedPlaylist(playlist LinkedPlaylist, addSongs, removeSongs bool) error {
	displayLinkedPlaylistProcessingHeader(playlist)

	originTracks, err := fetchOriginTracks(playlist)
	if err != nil {
		return err
	}

	for _, destination := range playlist.Destination {
		if err := processDestinationPlaylist(destination, originTracks, addSongs, removeSongs); err != nil {
			return err
		}
	}

	fmt.Println("└──────────────────────────────────────────────────────────────────────────────────────────")
	fmt.Println()

	return nil
}

func displayLinkedPlaylistProcessingHeader(playlist LinkedPlaylist) {
	fmt.Println("┌──────────────────────────────────────────────────────────────────────────────────────────")
	fmt.Printf("│ 🎧 Playlist: %s (%s)\n", playlist.Name, playlist.ID)
	fmt.Printf("│ 🔗 %s\n", buildPlaylistConnectionString(playlist))
	fmt.Println("│")
	fmt.Printf("│ ⏳ Elaborazione in corso...\n")
	fmt.Println("├──────────────────────────────────────────────────────────────────────────────────────────")
}

func buildPlaylistConnectionString(playlist LinkedPlaylist) string {
	originNames := make([]string, len(playlist.Origin))
	for i, origin := range playlist.Origin {
		originNames[i] = fmt.Sprintf("\"%s\"", origin.Name)
	}

	destinationNames := make([]string, len(playlist.Destination))
	for i, destination := range playlist.Destination {
		destinationNames[i] = fmt.Sprintf("\"%s\"", destination.Name)
	}

	return fmt.Sprintf("%s  ➜  %s", strings.Join(originNames, " + "), strings.Join(destinationNames, " + "))
}

func fetchOriginTracks(playlist LinkedPlaylist) ([]spotifyapi.ID, error) {
	log.Info("fetching_origin_tracks", map[string]interface{}{
		"linked_playlist_name": playlist.Name,
		"origin_count":         len(playlist.Origin),
	})

	var allTracks []spotifyapi.ID

	for _, origin := range playlist.Origin {
		tracks, err := spotify.GetTrackIDs(spotifyapi.ID(origin.ID))
		if err != nil {
			log.Error("failed_to_fetch_origin_tracks", err, map[string]interface{}{
				"playlist_name": origin.Name,
				"playlist_id":   origin.ID,
			})
			return nil, fmt.Errorf("failed to fetch tracks from origin playlist %s: %w", origin.Name, err)
		}

		log.Info("origin_tracks_fetched", map[string]interface{}{
			"playlist_name": origin.Name,
			"track_count":   len(tracks),
		})

		allTracks = append(allTracks, tracks...)
	}

	log.Info("total_origin_tracks_fetched", map[string]interface{}{
		"total_tracks": len(allTracks),
	})

	return allTracks, nil
}

func processDestinationPlaylist(destination Playlist, originTracks []spotifyapi.ID, addSongs, removeSongs bool) error {
	log.Info("processing_destination_playlist", map[string]interface{}{
		"playlist_name": destination.Name,
		"playlist_id":   destination.ID,
	})

	destinationTracks, err := spotify.GetTrackIDs(spotifyapi.ID(destination.ID))
	if err != nil {
		log.Error("failed_to_fetch_destination_tracks", err, map[string]interface{}{
			"playlist_name": destination.Name,
			"playlist_id":   destination.ID,
		})
		return fmt.Errorf("failed to fetch tracks from destination playlist %s: %w", destination.Name, err)
	}

	if addSongs {
		tracksToAdd := findMissingTracks(originTracks, destinationTracks)
		if err := addTracksToDestination(destination, tracksToAdd); err != nil {
			return err
		}
	}

	if removeSongs {
		tracksToRemove := findMissingTracks(destinationTracks, originTracks)
		if err := removeTracksFromDestination(destination, tracksToRemove); err != nil {
			return err
		}
	}

	return nil
}

func findMissingTracks(source, target []spotifyapi.ID) []spotifyapi.ID {
	targetSet := make(map[spotifyapi.ID]struct{}, len(target))
	for _, track := range target {
		targetSet[track] = struct{}{}
	}

	var missing []spotifyapi.ID
	for _, track := range source {
		if _, exists := targetSet[track]; !exists {
			missing = append(missing, track)
		}
	}

	return missing
}

func addTracksToDestination(destination Playlist, tracks []spotifyapi.ID) error {
	if len(tracks) == 0 {
		fmt.Printf("│ ❌ Nessuna canzone da aggiungere a %s\n", destination.Name)
		log.Info("no_tracks_to_add", map[string]interface{}{"playlist_name": destination.Name})
		return nil
	}

	displayTrackOperation("aggiunta", "a", destination.Name, len(tracks))

	log.Info("adding_tracks_to_playlist", map[string]interface{}{
		"playlist_name": destination.Name,
		"playlist_id":   destination.ID,
		"track_count":   len(tracks),
	})

	if err := spotify.AddTracksToPlaylist(tracks, spotifyapi.ID(destination.ID)); err != nil {
		log.Error("failed_to_add_tracks", err, map[string]interface{}{
			"playlist_name": destination.Name,
			"playlist_id":   destination.ID,
			"track_count":   len(tracks),
		})
		return fmt.Errorf("failed to add tracks to playlist %s: %w", destination.Name, err)
	}

	log.Info("tracks_added_successfully", map[string]interface{}{
		"playlist_name": destination.Name,
		"track_count":   len(tracks),
	})

	displayTrackOperationCompleted("aggiunta", "a", destination.Name, len(tracks))
	displayAddedTracks(tracks)

	return nil
}

func removeTracksFromDestination(destination Playlist, tracks []spotifyapi.ID) error {
	if len(tracks) == 0 {
		fmt.Printf("│ ❌ Nessuna canzone da rimuovere da %s\n", destination.Name)
		log.Info("no_tracks_to_remove", map[string]interface{}{"playlist_name": destination.Name})
		return nil
	}

	displayTrackOperation("rimozione", "da", destination.Name, len(tracks))

	log.Info("removing_tracks_from_playlist", map[string]interface{}{
		"playlist_name": destination.Name,
		"playlist_id":   destination.ID,
		"track_count":   len(tracks),
	})

	if err := spotify.RemoveTracksFromPlaylist(tracks, spotifyapi.ID(destination.ID)); err != nil {
		log.Error("failed_to_remove_tracks", err, map[string]interface{}{
			"playlist_name": destination.Name,
			"playlist_id":   destination.ID,
			"track_count":   len(tracks),
		})
		return fmt.Errorf("failed to remove tracks from playlist %s: %w", destination.Name, err)
	}

	log.Info("tracks_removed_successfully", map[string]interface{}{
		"playlist_name": destination.Name,
		"track_count":   len(tracks),
	})

	displayTrackOperationCompleted("rimossa", "da", destination.Name, len(tracks))
	displayRemovedTracks(tracks)

	return nil
}

func displayTrackOperation(operation, preposition, playlistName string, count int) {
	titleCaser := cases.Title(language.Italian)
	if count == 1 {
		fmt.Printf("│ ⏳ %s di 1 canzone %s %s...\n", titleCaser.String(operation), preposition, playlistName)
	} else {
		fmt.Printf("│ ⏳ %s di %d canzoni %s %s...\n", titleCaser.String(operation), count, preposition, playlistName)
	}
}

func displayTrackOperationCompleted(operation, preposition, playlistName string, count int) {
	verb := "Aggiunta"
	if operation == "rimossa" {
		verb = "Rimossa"
	}

	if count == 1 {
		fmt.Printf("│ ✅ %s 1 canzone %s %s\n", verb, preposition, playlistName)
	} else {
		fmt.Printf("│ ✅ %se %d canzoni %s %s\n", verb, count, preposition, playlistName)
	}
}

func displayAddedTracks(tracks []spotifyapi.ID) {
	displayTracksWithDetails("aggiunte", tracks)
}

func displayRemovedTracks(tracks []spotifyapi.ID) {
	displayTracksWithDetails("rimosse", tracks)
}

func displayTracksWithDetails(action string, tracks []spotifyapi.ID) {
	fmt.Printf("│     🎵 Canzoni %s:\n", action)

	trackDetails, err := getTrackDetails(tracks)
	if err != nil {
		log.Warn("failed_to_fetch_track_details", map[string]interface{}{"error": err.Error()})
		return
	}

	for _, track := range trackDetails {
		fmt.Printf("│       ↪ %s\n", track.Name)
	}
}

func displayUpdateCompletion() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║               ✅ AGGIORNAMENTO COMPLETATO ✅               ║")
	fmt.Println("║     Tutte le playlist collegate sono state aggiornate!     ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
}
