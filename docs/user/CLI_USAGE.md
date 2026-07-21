# Playlist Manager CLI - Guida all'Utilizzo

## Overview
La Playlist Manager CLI è ora completamente funzionante da linea di comando. Tutti i comandi supportano sia l'utilizzo interattivo che la modalità script/automatizzata.

## Comandi Disponibili

### Comandi Generali

#### 1. **Menu Interattivo**
```bash
./playlist-manager
```
Avvia il menu interattivo classico.

#### 2. **Mostra Tutte le Playlist**
```bash
./playlist-manager list
```
Elenca tutte le playlist disponibili con ID e proprietario.

Output:
```
Le tue playlist:
==============
1. Favoriti (123abc) 
2. Rock Classico (456def)
3. Pop Italiano (789ghi)
```

#### 3. **Mostra Brani di una Playlist**
```bash
./playlist-manager tracks <playlist_id>
```
Mostra tutti i brani contenuti in una playlist.

Esempio:
```bash
./playlist-manager tracks 123abc
```

Output:
```
Brani della playlist (totale: 42):
=================================
1. Song Title 1
2. Song Title 2
...
```

### Comandi di Backup

#### 4. **Backup di una Singola Playlist**
```bash
./playlist-manager backup <playlist_id>
```
Salva una playlist specifica in formato JSON.

Esempio:
```bash
./playlist-manager backup 123abc
```

Output:
```
💾 Salvataggio di 'Favoriti' in corso...
✅ Playlist 'Favoriti' salvata in:
📂 data/backup/userid/2024-01-15
```

La playlist viene salvata come: `data/backup/<userid>/<date>/<playlist_id>.json`

#### 5. **Backup di Tutte le Playlist Personali**
```bash
./playlist-manager backup
```
Salva tutte le playlist personali dell'utente.

Output:
```
💾 Backup di 5 playlist personali in corso...

  ⏳ Backup di 'Favoriti'...
  ✅ 'Favoriti' salvata
  ⏳ Backup di 'Rock Classico'...
  ✅ 'Rock Classico' salvata
  ...

✅ Backup completato! 5/5 playlist salvate
```

### Comandi di Restore

#### 6. **Ripristino di una Playlist**
```bash
./playlist-manager restore <backup_file>
```
Ripristina una playlist da un file di backup.

Esempi:
```bash
# Con percorso completo
./playlist-manager restore data/backup/userid/2024-01-15/123abc.json

# Con nome file semplice (ricerca automatica)
./playlist-manager restore 123abc.json
```

Il comando mostrerà un prompt interattivo:
```
🔄 Ripristino di 'Favoriti' (42 brani)
Playlist di destinazione disponibili:
=====================================
1. Favoriti (ID: 123abc)
2. Rock Classico (ID: 456def)
3. Nuova Playlist (ID: 789ghi)
🔙 0. Annulla

📥 Inserisci il numero della playlist di destinazione: 3
⏳ Ripristino di 'Favoriti' in 'Nuova Playlist' in corso...
✅ Ripristino completato! 42 brani aggiunti a 'Nuova Playlist'
```

### Comandi AI

#### 7. **Gestione Configurazione AI**
```bash
./playlist-manager ai <comando>
```

Comandi disponibili:
- `list` - Mostra le playlist configurate per l'AI
- `playlists` - Mostra le playlist Spotify disponibili
- `add <playlist_id> "<descrizione>"` - Aggiungi playlist per l'AI
- `remove <playlist_id>` - Rimuovi playlist dall'AI
- `update <playlist_id> "<nuova_descrizione>"` - Aggiorna descrizione
- `sort <source_playlist_id>` - Ordina una playlist usando l'AI
- `suggest <playlist_id> [--count N] [--json]` - Suggerisci canzoni

Esempi:
```bash
./playlist-manager ai list
./playlist-manager ai add 123abc "Playlist da ordinare per genere"
./playlist-manager ai sort 123abc
./playlist-manager ai suggest 123abc --count 10
./playlist-manager ai suggest 123abc --json
```

#### 8. **Suggerimenti Canzoni (AI)**
```bash
./playlist-manager ai suggest <playlist_id> [opzioni]
```

Opzioni:
- `--count N` - Numero di suggerimenti (default 5)
- `--json` - Output JSON per automazione
- `--interactive` - Modalità interattiva con creazione playlist

Esempio interattivo:
```bash
$ ./playlist-manager ai suggest 123abc

🎵 Suggerimenti per 'Rock Classics':
1. Led Zeppelin - Stairway to Heaven    [✅ Spotify]
2. Pink Floyd - Comfortably Numb        [✅ Spotify]
...

Seleziona brani da aggiungere:
  Numeri: 1,2,3    Range: 1-5    Tutti: all    Fine: done
> 1,3,5

Nome nuova playlist: Miei preferiti rock

✅ Playlist 'Miei preferiti rock' creata con 3 brani!
```

### Comandi Orphan Songs

#### 9. **Likes senza Playlist**
```bash
./playlist-manager orphans [opzioni]
```

Trova i brani con like che non sono presenti in nessuna playlist.

Opzioni:
- `--create` - Crea la playlist con i brani orfani
- `--dry-run` - Mostra i brani senza creare nulla (default)
- `--json` - Output JSON per automazione
- `--exclude <playlist_id>` - Escludi una playlist (ripetibile)

Esempi:
```bash
# Dry run (mostra brani orfani)
./playlist-manager orphans

# Crea playlist
./playlist-manager orphans --create

# Con esclusioni
./playlist-manager orphans --exclude abc123 --exclude def456

# Output JSON
./playlist-manager orphans --json
```

### Comandi Playlist Collegate

#### 8. **Gestione Playlist Collegate**
```bash
./playlist-manager linked <comando>
```

Comandi disponibili:
- `list` - Mostra le playlist collegate

Esempio:
```bash
./playlist-manager linked list
```

### Aiuto

#### 9. **Visualizza l'Aiuto**
```bash
./playlist-manager help
./playlist-manager -h
```

Mostra la guida con tutti i comandi disponibili e gli esempi di utilizzo.

## Struttura dei File di Backup

I file di backup vengono salvati in:
```
data/backup/
├── <user_id>/
│   ├── 2024-01-15/
│   │   ├── 123abc.json (Playlist personale)
│   │   ├── 456def.json
│   │   └── 789ghi.json
│   ├── 2024-01-14/
│   │   └── 123abc.json
│   └── altre/
│       └── 2024-01-15/
│           └── external_playlist.json (Playlist di altri utenti)
```

### Formato del File JSON

```json
{
  "id": "123abc",
  "name": "Favoriti",
  "tracks": ["spotify:track:id1", "spotify:track:id2", ...]
}
```

## Script di Automazione

Esempi di utilizzo in script bash:

### Backup Giornaliero
```bash
#!/bin/bash
./playlist-manager backup >> backup_$(date +%Y-%m-%d).log 2>&1
echo "Backup completato: $(date)"
```

### Backup e Upload
```bash
#!/bin/bash
./playlist-manager backup
BACKUP_DIR=$(date +data/backup/userid/%Y-%m-%d)
gsutil -m cp -r "$BACKUP_DIR" gs://my-backup-bucket/
echo "Backup caricato su Google Cloud Storage"
```

## Gestione degli Errori

Tutti i comandi ritornano codici di uscita appropriati:
- `0` - Successo
- `1` - Errore generico
- `2` - Parametri non validi

Esempio di controllo in script:
```bash
./playlist-manager backup playlist_id
if [ $? -eq 0 ]; then
    echo "✅ Backup completato"
else
    echo "❌ Errore durante il backup"
    exit 1
fi
```

## Autenticazione

La CLI richiede che l'utente sia autenticato con Spotify. Se non sei autenticato:
```bash
./playlist-manager
# Questo avvierà il flusso di autenticazione nel menu interattivo
```

Una volta autenticato, i token vengono salvati in `data/auth/token.json` e riutilizzati per i comandi successivi.

## Logging

Tutti i comandi registrano le operazioni nel file `log.json`. Questo è utile per il debugging e l'audit trail.

Esempio:
```json
{
  "timestamp": "2024-01-15T10:30:45Z",
  "level": "INFO",
  "message": "Backup playlist completato",
  "playlistName": "Favoriti",
  "playlistID": "123abc",
  "backupDir": "data/backup/userid/2024-01-15"
}
```

## Tips e Trucchi

### Esportare una Playlist in CSV
```bash
./playlist-manager tracks 123abc | grep "^[0-9]" | awk -F' ' '{$1=""; print $0}' > playlist_export.csv
```

### Backup Multi-Utente
```bash
for user in user1 user2 user3; do
    # Cambiare utente Spotify
    ./playlist-manager  # Menu interattivo
done
```

### Verificare lo Stato di un Backup
```bash
ls -la data/backup/userid/*/
# Mostra tutte le cartelle di backup con date e dimensioni
```

## Troubleshooting

### "Non sei autenticato a Spotify"
Soluzione: Avvia `./playlist-manager` e completa l'autenticazione nel menu.

### "Playlist non trovata"
Soluzione: Verifica l'ID playlist con `./playlist-manager list`

### "File di backup non trovato"
Soluzione: Usa il percorso completo o verifica che il file esista con `ls -la data/backup/`

### "Errore nel parsing del file di backup"
Soluzione: Il file JSON potrebbe essere corrotto. Verifica il contenuto con `cat` e ricrea il backup.

## Novità nella v0.5.0

✅ Backup e restore completamente implementati da CLI  
✅ Supporto per backup multipli senza interazione  
✅ Gestione automatica delle strutture di directory  
✅ Logging completo di tutte le operazioni  
✅ Messaggi di errore chiari e utili  
✅ Compatibilità con script shell e automazione  

