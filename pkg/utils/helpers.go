package utils

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FormatDuration formate une durée de manière lisible pour un humain
func FormatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// TruncateString tronque une chaîne si elle dépasse max, en ajoutant "..."
func TruncateString(s string, max int) string {
	if max < 4 { // Sécurité pour éviter les panic sur les petites longueurs
		return s
	}
	runes := []rune(s) // Utilisation de runes pour supporter l'UTF-8 (emojis, etc.)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-3]) + "..."
}

// SafeWriteFile écrit le contenu dans un fichier et crée les dossiers parents si nécessaire
func SafeWriteFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}
	return os.WriteFile(path, content, 0644)
}

// ParseRepo extrait le propriétaire et le nom d'un dépôt au format "owner/name"
func ParseRepo(repo string) (owner, name string, err error) {
	parts := strings.Split(repo, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repo format: '%s', expected 'owner/name'", repo)
	}
	return parts[0], parts[1], nil
}

// ConfirmPrompt demande une confirmation à l'utilisateur (y/N)
// Utilise bufio pour éviter les problèmes de résidus dans le buffer stdin
func ConfirmPrompt(question string) bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s [y/N]: ", question)
	
	response, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

// Pluralize retourne le singulier ou le pluriel selon le compte
func Pluralize(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}

// IsValidURL vérifie sommairement si une chaîne commence par un protocole web
func IsValidURL(s string) bool {
	s = strings.ToLower(s)
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// GetHomeDir retourne le chemin du répertoire personnel de l'utilisateur
func GetHomeDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return home, nil
}

// FileExists vérifie l'existence d'un fichier sur le disque
func FileExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// ReadFileOrStdin lit le contenu d'un fichier ou de l'entrée standard si le chemin est "-"
func ReadFileOrStdin(path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}
	
	// Vérification de sécurité avant lecture
	if !FileExists(path) {
		return nil, fmt.Errorf("file not found: %s", path)
	}
	
	return os.ReadFile(path)
}