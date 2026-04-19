# playlist-manager

Applicazione da terminale per gestire delle playlist su [Spotify](https://spotify.com)

⌨️ Codice scritto in inglese, prima o poi metterò la documentazione e le stringhe del programma anche in inglese
<br> 🇬🇧 The code is already written in English, someday I will put the documentation and program strings in English as well

⚠️ Quello che c'è dovrebbe funzionare ma non è garantito, ho effettuato un test ridotto

🐛 Se trovi un problema o vorresti una nuova funzionalità apri un [issue](https://github.com/matteolomba/playlist-manager-cli/issues) o una [pull request](https://github.com/matteolomba/playlist-manager-cli/pulls)

## Cosa ci puoi fare

- Il backup e ripristino di playlist da Spotify come file JSON

- Gestire delle playlist collegate, cos'è una playlist collegata?
<br> Una playlist collegata è una playlist che contiene tutte le canzoni di almeno 2 playlist, con la conseguente aggiunta/rimozione (dalla playlist di destinazione) delle canzoni che sono state aggiunte/rimosse dalle playlist originali. Per effettuare l'aggiornamento bisogna usare la scelta dedicata nel menu

- **Smistamento intelligente con AI**: Utilizza Google Gemini per analizzare le tracce di una playlist "Da smistare" e spostarle automaticamente nelle playlist più appropriate in base ai generi, artisti e caratteristiche musicali. Richiede una chiave API di Google Gemini configurata nel file `.env` e la configurazione delle playlist di destinazione con descrizioni personalizzate

## Primo avvio e configurazione

Per utilizzare l'applicazione è necessario creare un'applicazione su Spotify e ottenere le credenziali per l'accesso all'API, ottienile [qui](https://developer.spotify.com/dashboard)

Una volta ottenute, vanno inserite nel file `.env` nella root del progetto/eseguibile. L'esempio e le informazioni sono nel file `.env.example`, basta rinominarlo in `.env` e inserire i dati

Per utilizzare la funzionalità di smistamento con AI, è necessaria anche una chiave API di Google Gemini, ottenibile da [Google AI Studio](https://makersuite.google.com/app/apikey)

### Configurazione AI

Prima di utilizzare lo smistamento AI, devi configurare le playlist di destinazione:

1. Seleziona l'opzione "Configura playlist per AI" dal menu principale
2. Aggiungi le playlist che vuoi utilizzare come destinazioni per lo smistamento
3. Per ogni playlist, fornisci una descrizione personalizzata che aiuti l'AI a capire quando inserire le canzoni (es. "Playlist per musica rock energica", "Canzoni rilassanti per studiare", ecc.)
4. Una volta configurate le playlist

**Nota**: Puoi vedere un esempio di configurazione nel file `examples/data/ai_config.example.json`

## Come usare

### Menu Interattivo

Avvia il programma senza argomenti per il menu interattivo:

```bash
./playlist-manager
```

Il menu include ora l'opzione **"8. Gestisci AI"** che porta a un sottomenu completo con tutte le operazioni AI:

- Visualizza playlist configurate per AI
- Visualizza playlist Spotify disponibili
- Aggiungi playlist alla configurazione AI
- Rimuovi playlist dalla configurazione AI
- Modifica descrizione playlist AI
- Smista playlist con AI

### Linea di Comando (CLI)

Il programma supporta comandi CLI per configurazione AI:

#### Comandi AI

- `ai list` - Mostra playlist configurate per AI
- `ai playlists` - Mostra playlist Spotify disponibili
- `ai add <id> <descrizione>` - Aggiungi playlist alla configurazione AI
- `ai remove <id>` - Rimuovi playlist dalla configurazione AI
- `ai update <id> <descrizione>` - Aggiorna descrizione playlist AI
- `ai sort <source_id>` - Smista playlist con AI

#### Esempi

```bash
./playlist-manager ai list
./playlist-manager ai add 123456789 "Playlist per rock energico"
./playlist-manager ai sort abcdef123
./playlist-manager help
```

#### Script Demo

Esegui `demo_cli.sh` per vedere una dimostrazione dei comandi CLI disponibili.

## Crediti

- [zmb3's spotify wrapper](https://github.com/zmb3/spotify/) - Go wrapper used to interact with [Spotify's Web API](https://developer.spotify.com/documentation/web-api)
- [Google Gemini](https://ai.google.dev/) - AI utilizzata per lo smistamento intelligente delle playlist
