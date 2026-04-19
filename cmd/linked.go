package cmd

import (
	"fmt"
	"playlist-manager/pkg/terminal"
)

// HandleLinkedList mostra le playlist collegate configurate
func HandleLinkedList() error {
	fmt.Println("Playlist collegate configurate:")
	fmt.Println("================================")
	fmt.Println("(Funzionalità in sviluppo - Usa il menu interattivo per gestire le playlist collegate)")
	return nil
}

// HandleLinkedMenu apre il menu interattivo per la gestione delle playlist collegate
func HandleLinkedMenu() error {
	return terminal.LinkedMenu()
}
