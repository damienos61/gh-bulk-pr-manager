#!/bin/bash
set -e

# Couleurs
BLUE='\033[0;34m'
GREEN='\033[0;32m'
NC='\033[0m'

echo -e "${BLUE}🚀 Creating release for gh-bulk-pr-manager...${NC}"

# Gestion de la version
RAW_VERSION=${1:-$(git describe --tags --abbrev=0 2>/dev/null || echo "v0.1.0")}
VERSION=${RAW_VERSION#v} # Enlever le 'v' pour le binaire
REPO="username/gh-bulk-pr-manager"
BUILD_DIR="dist"
BINARY_NAME="gh-bulk-pr"

# Nettoyage
echo "🧹 Cleaning previous builds..."
rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR"

# Plateformes cibles
PLATFORMS=(
    "linux/amd64"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
)

# Compilation croisée
echo -e "${BLUE}🔨 Building binaries...${NC}"
for PLATFORM in "${PLATFORMS[@]}"; do
    GOOS=${PLATFORM%/*}
    GOARCH=${PLATFORM#*/}
    
    # Nom du fichier binaire spécifique
    FILENAME="${BINARY_NAME}-${VERSION}-${GOOS}-${GOARCH}"
    if [ "$GOOS" = "windows" ]; then
        FILENAME="$FILENAME.exe"
    fi
    
    OUTPUT_PATH="$BUILD_DIR/$FILENAME"
    
    echo "   ➔ Building for $GOOS/$GOARCH..."
    # Injection de la version via ldflags
    GOOS=$GOOS GOARCH=$GOARCH go build \
        -ldflags "-X main.version=$VERSION -s -w" \
        -o "$OUTPUT_PATH" ./main.go
    
    # Rendre exécutable
    if [ "$GOOS" != "windows" ]; then
        chmod +x "$OUTPUT_PATH"
    fi
done

# Création des archives et checksums individuels
echo -e "${BLUE}📦 Creating release archives...${NC}"
cd "$BUILD_DIR"
for file in ${BINARY_NAME}-*; do
    echo "   ➔ Archiving $file..."
    if [[ "$file" == *.exe ]]; then
        zip -q "${file%.exe}.zip" "$file"
        sha256sum "${file%.exe}.zip" >> checksums.txt
    else
        tar -czf "$file.tar.gz" "$file"
        sha256sum "$file.tar.gz" >> checksums.txt
    fi
    # On garde les archives, on supprime les binaires nus
    rm "$file"
done

# Génération des Release Notes
echo -e "${BLUE}📝 Generating release notes...${NC}"
cat > "release-notes.md" << EOF
# gh-bulk-pr-manager v$VERSION

## 🚀 Key Features
- **Bulk Operations**: Merge, Label, Close, and Assign multiple PRs at once.
- **Smart Filtering**: Filter by author, label, state, date (e.g., \`created>7d\`), and more.
- **Interactive Mode**: Navigate and manage PRs with a beautiful terminal UI.
- **Dry-run Protection**: Preview changes before they happen.

## 📋 Quick Start

\`\`\`bash
# Install (example for Linux/amd64)
curl -L https://github.com/$REPO/releases/download/v$VERSION/gh-bulk-pr-$VERSION-linux-amd64.tar.gz | tar xz

# List and filter
gh-bulk-pr list --repo owner/repo --filters "state:open,label:bug"
\`\`\`

## 📊 Checksums (SHA256)
\`\`\`
$(cat checksums.txt)
\`\`\`

---
*Generated on $(date '+%Y-%m-%d %H:%M:%S')*
EOF

echo -e "${GREEN}✅ Release artifacts created in $BUILD_DIR/${NC}"
ls -1 *.tar.gz *.zip checksums.txt

# Optionnel : Publication automatique si GitHub CLI est installé
if command -v gh &> /dev/null && [ -n "$GITHUB_TOKEN" ]; then
    echo -e "\n${BLUE}✨ GitHub CLI detected. Would you like to create the release now?${NC}"
    read -p "[y/N]: " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        gh release create "v$VERSION" *.tar.gz *.zip checksums.txt \
            --title "v$VERSION" \
            --notes-file release-notes.md
        echo -e "${GREEN}🚀 Release v$VERSION published!${NC}"
    fi
else
    echo -e "\n${BLUE}💡 To publish this release manually:${NC}"
    echo "gh release create v$VERSION $BUILD_DIR/*.tar.gz $BUILD_DIR/*.zip $BUILD_DIR/checksums.txt --notes-file $BUILD_DIR/release-notes.md"
fi