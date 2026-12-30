package platform

import (
	"os"
	"path/filepath"
)

func HomeDir() (string, error) {
	return os.UserHomeDir()
}

func LunaraHome() (string, error) {
	home, err := HomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".lunara"), nil
}

func ConfigPath() (string, error) {
	home, err := LunaraHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "config.json"), nil
}

func BinDir() (string, error) {
	home, err := LunaraHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "bin"), nil
}

func RuntimeDir() (string, error) {
	home, err := LunaraHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "runtimes"), nil
}

func ServiceDir() (string, error) {
	home, err := LunaraHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "services"), nil
}

func ProjectDir() (string, error) {
	home, err := LunaraHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "projects"), nil
}

func LogDir() (string, error) {
	home, err := LunaraHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "logs"), nil
}

func CacheDir() (string, error) {
	home, err := LunaraHome()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "cache"), nil
}

func Directories() ([]string, error) {
	home, err := LunaraHome()
	if err != nil {
		return nil, err
	}

	return []string{
		home,
		filepath.Join(home, "bin"),
		filepath.Join(home, "runtimes"),
		filepath.Join(home, "services"),
		filepath.Join(home, "projects"),
		filepath.Join(home, "logs"),
		filepath.Join(home, "cache"),
	}, nil
}
