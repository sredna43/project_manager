package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func GetDataPath() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" || !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "project_manager", "pm.db"), nil
}

func CreateProjectLocation(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("project location cannot be empty")
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve project location: %w", err)
	}

	if err := os.MkdirAll(absolutePath, 0o755); err != nil {
		return "", fmt.Errorf("create project location %q: %w", absolutePath, err)
	}

	return absolutePath, nil
}

func PathExistsOnSystem(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
