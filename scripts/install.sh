#!/bin/bash
set -e

# Couleurs pour le terminal
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🔧 Installing gh-bulk-pr-manager...${NC}"

# 1. Vérification des dépendances
check_cmd() {
    if ! command -v "$1" &> /dev/null; then
        echo -e "${RED}❌ $1 is not installed.${NC} Please install it to continue."
        exit 1
    fi
}

check_cmd "go"
check_cmd "git"

# 2. Vérification de la version de Go (1.21+)
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.21"
if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo -e "${RED}❌ Go version $GO_VERSION is too old.${NC} Need $REQUIRED_VERSION or later."
    exit 1
fi

# 3. Préparation du répertoire
REPO_NAME="gh-bulk-pr-manager"
if [ -d "$REPO_NAME" ]; then
    echo "📁 Repository exists, updating..."
    cd "$REPO_NAME"
    git pull
else
    echo "📥 Cloning repository..."
    # Remplace par l'URL réelle si nécessaire
    git clone https://github.com/username/gh-bulk-pr-manager.git
    cd "$REPO_NAME"
fi

# 4. Compilation
echo -e "${BLUE}🔨 Building binary...${NC}"
go mod tidy
go build -o gh-bulk-pr ./main.go

# 5. Détermination du répertoire d'installation
if [[ "$OSTYPE" == "darwin"* ]]; then
    INSTALL_DIR="/usr/local/bin"
else
    # Pour Linux, on privilégie ~/.local/bin pour éviter sudo si possible
    INSTALL_DIR="$HOME/.local/bin"
fi

mkdir -p "$INSTALL_DIR"

echo -e "📦 Installing to ${BLUE}$INSTALL_DIR${NC}..."
if [ -w "$INSTALL_DIR" ]; then
    cp gh-bulk-pr "$INSTALL_DIR/"
else
    sudo cp gh-bulk-pr "$INSTALL_DIR/"
fi

# 6. Mise à jour du PATH (uniquement si nécessaire)
if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
    echo -e "${BLUE}📝 Adding $INSTALL_DIR to PATH...${NC}"
    
    # Détection du shell et mise à jour du fichier de profil adéquat
    SHELL_PROFILE=""
    case $SHELL in
        */zsh)  SHELL_PROFILE="$HOME/.zshrc" ;;
        */bash) SHELL_PROFILE="$HOME/.bashrc" ;;
        *)      SHELL_PROFILE="$HOME/.profile" ;;
    esac

    if [ -n "$SHELL_PROFILE" ]; then
        echo "export PATH=\"\$PATH:$INSTALL_DIR\"" >> "$SHELL_PROFILE"
        echo -e "✨ Added to $SHELL_PROFILE. Run: ${GREEN}source $SHELL_PROFILE${NC}"
    fi
fi

# 7. Initialisation de la configuration
CONFIG_DIR="$HOME/.config/gh-bulk-pr"
mkdir -p "$CONFIG_DIR"
CONFIG_FILE="$CONFIG_DIR/config.yaml"

if [ ! -f "$CONFIG_FILE" ]; then
    cat > "$CONFIG_FILE" << EOF
# gh-bulk-pr configuration
default_repo: ""
github_token: ""  # Uses GITHUB_TOKEN environment variable if empty
max_workers: 5
dry_run_by_default: false

default_labels:
  automated: "🤖"
  bug: "🐛"
  feature: "✨"
  hotfix: "🚑"
EOF
    echo -e "📝 Created sample config at ${BLUE}$CONFIG_FILE${NC}"
fi

echo -e "${GREEN}✅ Installation complete!${NC}"
echo ""
echo -e "${BLUE}🎮 Usage examples:${NC}"
echo "  gh-bulk-pr list --repo owner/repo"
echo "  gh-bulk-pr label --repo owner/repo --add 'bug' --filters 'state:open'"
echo "  gh-bulk-pr merge --repo owner/repo --filters 'label:ready-to-merge'"
echo ""
echo -e "📚 For more info: ${GREEN}gh-bulk-pr --help${NC}"