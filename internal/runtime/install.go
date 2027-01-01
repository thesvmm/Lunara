package runtime

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thesvmm/Lunara/internal/platform"
)

var client = &http.Client{Timeout: 15 * time.Minute}

func Install(rt Runtime) (string, error) {
	artifact, err := Resolve(rt)
	if err != nil {
		return "", err
	}

	runtimeDir, err := platform.RuntimeDir()
	if err != nil {
		return "", err
	}

	parent := filepath.Join(runtimeDir, artifact.Runtime.Name)
	target := filepath.Join(parent, artifact.Runtime.Version)

	if _, err := os.Stat(target); err == nil {
		return target, nil
	}

	if err := os.MkdirAll(parent, 0755); err != nil {
		return "", fmt.Errorf("create runtime directory: %w", err)
	}

	stagging, err := os.MkdirTemp(parent, ".install-*")
	if err != nil {
		return "", fmt.Errorf("create stagging directory: %w", err)
	}
	defer os.RemoveAll(stagging)

	content := filepath.Join(stagging, "content")
	if err := os.Mkdir(content, 0755); err != nil {
		return "", fmt.Errorf("create stagging directory: %w", err)
	}

	for _, archive := range artifact.Archives {
		if err := unpack(archive, content); err != nil {
			return "", err
		}
	}

	if err := os.Rename(content, target); err != nil {
		return "", fmt.Errorf("finish installation: %w", err)
	}

	return target, nil
}

// unpack downloads, verifies and extracts one archive.
func unpack(archive Archive, destination string) error {
	path, err := download(archive)
	if err != nil {
		return err
	}
	defer os.Remove(path)

	extract := extractTarGz
	switch {
	case strings.HasSuffix(archive.URL, ".zip"):
		extract = extractZip
	case strings.HasSuffix(archive.URL, ".tar.xz"):
		extract = extractTarXz
	}

	if err := extract(path, destination, archive.TopDirectory); err != nil {
		return fmt.Errorf("extract %s: %w", archive.URL, err)
	}

	return nil
}

func download(archive Archive) (path string, err error) {
	cacheDir, err := platform.CacheDir()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return "", fmt.Errorf("create cache directory: %w", err)
	}

	hash, err := newHash(archive.Checksum)
	if err != nil {
		return "", err
	}

	response, err := get(archive.URL)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	file, err := os.CreateTemp(cacheDir, "download-*")
	if err != nil {
		return "", fmt.Errorf("create download file: %w", err)
	}

	defer func() {
		file.Close()
		if err != nil {
			os.Remove(file.Name())
		}
	}()

	if _, err := io.Copy(io.MultiWriter(file, hash), response.Body); err != nil {
		return "", fmt.Errorf("download %s: %w", archive.URL, err)
	}

	if got := hex.EncodeToString(hash.Sum(nil)); got != archive.Checksum {
		return "", fmt.Errorf("checksum mismatch for %s: expected %s, got %s", archive.URL, archive.Checksum, got)
	}

	if err := file.Close(); err != nil {
		return "", fmt.Errorf("save download: %w", err)
	}

	return file.Name(), nil
}

// newHash returns the hash function that matches the length of the checksum.
func newHash(checksum string) (hash.Hash, error) {
	switch len(checksum) {
	case hex.EncodedLen(sha256.Size):
		return sha256.New(), nil
	case hex.EncodedLen(sha512.Size):
		return sha512.New(), nil
	default:
		return nil, fmt.Errorf("invalid checksum %q", checksum)
	}
}

func get(url string) (*http.Response, error) {
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("get %s: %s", url, response.Status)
	}

	return response, nil
}
