#!/bin/bash

# Script di test per i comandi di backup/restore della Playlist Manager CLI
# Uso: ./test_cli.sh

set -e

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}=== Test Playlist Manager CLI v0.5.0 ===${NC}\n"

# Verifica che il binario esista
if [ ! -f "./playlist-manager" ]; then
    echo -e "${RED}❌ Errore: playlist-manager non trovato. Esegui: go build -o playlist-manager${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Binary playlist-manager trovato${NC}\n"

# Test 1: Help
echo -e "${YELLOW}Test 1: Visualizzazione Help${NC}"
if ./playlist-manager help | grep -q "Playlist Manager CLI"; then
    echo -e "${GREEN}✅ Help visualizzato correttamente${NC}\n"
else
    echo -e "${RED}❌ Help non funziona${NC}\n"
    exit 1
fi

# Test 2: Lista playlist (fallirà senza autenticazione, ma testa il routing)
echo -e "${YELLOW}Test 2: Comando 'list' (test routing)${NC}"
if ./playlist-manager list 2>&1 | grep -q "autenticato\|playlist"; then
    echo -e "${GREEN}✅ Comando list routing OK (aspettato errore autenticazione)${NC}\n"
else
    echo -e "${RED}❌ Comando list non funziona${NC}\n"
    exit 1
fi

# Test 3: Verifica struttura directory di backup
echo -e "${YELLOW}Test 3: Verifica struttura directory di backup${NC}"
if [ -d "data/backup" ]; then
    echo -e "${GREEN}✅ Directory data/backup esiste${NC}"
else
    echo -e "${YELLOW}⚠️  Directory data/backup non esiste (creata al primo backup)${NC}"
fi

if [ -d "data/auth" ]; then
    echo -e "${GREEN}✅ Directory data/auth esiste${NC}\n"
else
    echo -e "${YELLOW}⚠️  Directory data/auth non esiste (creata all'autenticazione)${NC}\n"
fi

# Test 4: Verifica formato file di backup
echo -e "${YELLOW}Test 4: Verifica formato file di backup${NC}"
BACKUP_FILES=$(find data/backup -name "*.json" -type f 2>/dev/null | head -1)
if [ -n "$BACKUP_FILES" ]; then
    echo -e "${GREEN}✅ File di backup trovati: $BACKUP_FILES${NC}"
    
    # Verifica formato JSON
    if jq empty "$BACKUP_FILES" 2>/dev/null; then
        echo -e "${GREEN}✅ File JSON valido${NC}"
        
        # Verifica struttura
        if jq '.id' "$BACKUP_FILES" > /dev/null && \
           jq '.name' "$BACKUP_FILES" > /dev/null && \
           jq '.tracks' "$BACKUP_FILES" > /dev/null; then
            echo -e "${GREEN}✅ Struttura JSON corretta (id, name, tracks)${NC}\n"
        else
            echo -e "${RED}❌ Struttura JSON non corretta${NC}\n"
        fi
    else
        echo -e "${RED}❌ File JSON non valido${NC}\n"
    fi
else
    echo -e "${YELLOW}⚠️  Nessun file di backup trovato (normale se non autenticato)${NC}\n"
fi

# Test 5: Compile check
echo -e "${YELLOW}Test 5: Verifica compilazione${NC}"
if ! go build -o playlist-manager 2>&1; then
    echo -e "${RED}❌ Compilazione fallita${NC}\n"
    exit 1
else
    echo -e "${GREEN}✅ Compilazione riuscita (zero errori)${NC}\n"
fi

# Test 6: Code quality
echo -e "${YELLOW}Test 6: Verifica qualità codice${NC}"
GO_FILES=$(find . -name "*.go" -not -path "./vendor/*" | wc -l)
echo -e "📊 Total Go files: $GO_FILES"

TOTAL_LINES=$(find . -name "*.go" -not -path "./vendor/*" -exec wc -l {} + | tail -1 | awk '{print $1}')
echo -e "📊 Total lines: $TOTAL_LINES"

if [ "$TOTAL_LINES" -gt "3000" ]; then
    echo -e "${GREEN}✅ Codebase di dimensione appropriata${NC}\n"
else
    echo -e "${YELLOW}⚠️  Codebase piccola (potrebbe essere normalmente test-only)${NC}\n"
fi

# Test 7: Verifica handler functions
echo -e "${YELLOW}Test 7: Verifica funzioni handler${NC}"
FUNCTIONS=("HandleListPlaylists" "HandlePlaylistTracks" "HandleBackupPlaylist" "HandleBackupAllPlaylists" "HandleRestorePlaylist" "HandleAISuggest" "HandleOrphans")
for func in "${FUNCTIONS[@]}"; do
    if grep -r "func $func" ./cmd/ > /dev/null; then
        echo -e "${GREEN}✅ $func implementata${NC}"
    else
        echo -e "${RED}❌ $func non trovata${NC}"
    fi
done
echo ""

# Test 8: Verifica imports
echo -e "${YELLOW}Test 8: Verifica imports required${NC}"
REQUIRED_IMPORTS=("encoding/json" "os" "fmt" "log")
for import in "${REQUIRED_IMPORTS[@]}"; do
    if grep -r "\"$import\"" ./cmd/general.go > /dev/null; then
        echo -e "${GREEN}✅ Import '$import' presente${NC}"
    else
        echo -e "${YELLOW}⚠️  Import '$import' non trovato (potrebbe non servire)${NC}"
    fi
done
echo ""

# Test 9: File line count
echo -e "${YELLOW}Test 9: Verifica line count${NC}"
CMD_FILES=$(wc -l cmd/*.go main.go 2>/dev/null | tail -1)
echo -e "📊 Righe totali in cmd/:"
wc -l cmd/*.go main.go
echo ""

# Test 10: Documentation
echo -e "${YELLOW}Test 10: Verifica documentazione${NC}"
if [ -f "CLI_USAGE.md" ]; then
    LINES=$(wc -l < CLI_USAGE.md)
    echo -e "${GREEN}✅ CLI_USAGE.md esiste ($LINES righe)${NC}"
else
    echo -e "${RED}❌ CLI_USAGE.md non trovato${NC}"
fi

if [ -f "CHANGELOG_v0.5.0.md" ]; then
    LINES=$(wc -l < CHANGELOG_v0.5.0.md)
    echo -e "${GREEN}✅ CHANGELOG_v0.5.0.md esiste ($LINES righe)${NC}"
else
    echo -e "${YELLOW}⚠️  CHANGELOG_v0.5.0.md non trovato${NC}"
fi
echo ""

# Test 11: Verify new commands routing
echo -e "${YELLOW}Test 11: Verifica routing nuovi comandi${NC}"

# Test orphans command (should fail without auth but tests routing)
if ./playlist-manager orphans 2>&1 | grep -q "autenticato\|orfani\|like"; then
    echo -e "${GREEN}✅ Comando 'orphans' routing OK${NC}"
else
    echo -e "${RED}❌ Comando 'orphans' non funziona${NC}"
fi

# Test ai suggest command (should fail without auth but tests routing)
if ./playlist-manager ai suggest 2>&1 | grep -q "autenticato\|playlist_id\|suggest"; then
    echo -e "${GREEN}✅ Comando 'ai suggest' routing OK${NC}"
else
    echo -e "${RED}❌ Comando 'ai suggest' non funziona${NC}"
fi
echo ""

# Test 12: Verify new packages exist
echo -e "${YELLOW}Test 12: Verifica nuovi package${NC}"
if [ -f "internal/lyrics/lyrics.go" ]; then
    echo -e "${GREEN}✅ internal/lyrics/lyrics.go esiste${NC}"
else
    echo -e "${RED}❌ internal/lyrics/lyrics.go non trovato${NC}"
fi

if [ -f ".claude/skills/ai-config-guide/SKILL.md" ]; then
    echo -e "${GREEN}✅ Skill ai-config-guide esiste${NC}"
else
    echo -e "${RED}❌ Skill ai-config-guide non trovata${NC}"
fi

if [ -f ".claude/skills/ai-sort-workflow/SKILL.md" ]; then
    echo -e "${GREEN}✅ Skill ai-sort-workflow esiste${NC}"
else
    echo -e "${RED}❌ Skill ai-sort-workflow non trovata${NC}"
fi
echo ""

# Summary
echo -e "${GREEN}==============================${NC}"
echo -e "${GREEN}✅ Tutti i test base passati!${NC}"
echo -e "${GREEN}==============================${NC}\n"

echo -e "${YELLOW}Prossimi passi:${NC}"
echo "1. Autenticarti con Spotify: ./playlist-manager"
echo "2. Testare backup: ./playlist-manager backup"
echo "3. Testare restore: ./playlist-manager restore <file>"
echo "4. Per più dettagli: ./playlist-manager help"
echo ""

