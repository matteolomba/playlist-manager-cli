package main

import (
	"fmt"
	"os"
	"playlist-manager/cmd"
	"playlist-manager/internal/config"
	"playlist-manager/internal/spotify"
	log "playlist-manager/pkg/logger"
	"playlist-manager/pkg/terminal"
)

func main() {
	appConfig, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore configurazione: %v\n", err)
		os.Exit(1)
	}

	log.Init(appConfig.LogLevel)
	log.Info("Logger: inizializzato")
	spotify.Init()

	if len(os.Args) > 1 {
		if err := cmd.HandleCLI(os.Args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "Errore: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := terminal.Display(); err != nil {
		log.Fatal(err)
	}
}
