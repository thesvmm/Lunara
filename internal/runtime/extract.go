package runtime

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
)

func extractTarGz(archive, destination string, topDirectory bool) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()

	compressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer compressed.Close()

	root, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer root.Close()

	reader := tar.NewReader(compressed)

	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return err
		}

		name := entryName(header.Name, topDirectory)
		if name == "" {
			continue
		}

		switch header.Typeflag {
		case tar.TypeDir:
			err = root.MkdirAll(name, 0755)
		case tar.TypeReg:
			err = writeFile(root, name, header.FileInfo().Mode().Perm(), reader)
		case tar.TypeSymlink:
			if err = root.MkdirAll(path.Dir(name), 0755); err == nil {
				err = root.Symlink(header.Linkname, name)
			}
		default:
			err = fmt.Errorf("unsupported entry type %q", header.Typeflag)
		}

		if err != nil {
			return fmt.Errorf("%s: %w", header.Name, err)
		}
	}
}

func extractZip(archive, destination string, topDirectory bool) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()

	root, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer root.Close()

	for _, entry := range reader.File {
		name := entryName(entry.Name, topDirectory)
		if name == "" {
			continue
		}

		if err := extractZipEntry(root, name, entry); err != nil {
			return fmt.Errorf("%s: %w", entry.Name, err)
		}
	}

	return nil
}

func extractZipEntry(root *os.Root, name string, entry *zip.File) error {
	if entry.FileInfo().IsDir() {
		return root.MkdirAll(name, 0755)
	}

	content, err := entry.Open()
	if err != nil {
		return err
	}
	defer content.Close()

	return writeFile(root, name, 0755, content)
}

func writeFile(root *os.Root, name string, mode fs.FileMode, content io.Reader) error {
	if err := root.MkdirAll(path.Dir(name), 0755); err != nil {
		return err
	}

	file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}

	_, err = io.Copy(file, content)

	return errors.Join(err, file.Close())
}

// entryName turns "node-v22.24.0-linux-x64/bin/node" into "bin/node" if the
// archive has everything inside one folder.
func entryName(name string, topDirectory bool) string {
	if topDirectory {
		_, name, _ = strings.Cut(name, "/")
	}

	return strings.TrimSuffix(name, "/")
}
