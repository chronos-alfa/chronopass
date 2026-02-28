/*
Package used for archiving and un-archiving folders using zip.
*/
package archiv

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ArchiveFolder archives the folder using the zip compression
func ArchiveFolder(folderPath string, w io.Writer) error {
	zipw := zip.NewWriter(w)
	defer zipw.Close()

	fs := os.DirFS(folderPath)

	if err := zipw.AddFS(fs); err != nil {
		return fmt.Errorf("Couldn't write the path to the zip file. %w", err)
	}

	if err := zipw.Close(); err != nil {
		return fmt.Errorf("Couldn't push the data to the zip file. %w", err)
	}

	return nil
}

// UnarchiveZip extracts the data from the zipFile to the targetLocation
func UnarchiveZip(zipFile string, targetLocation string) error {
	if err := os.MkdirAll(targetLocation, 0740); err != nil {
		return fmt.Errorf("Couldn't create the target location: %w", err)
	}

	r, err := zip.OpenReader(zipFile)

	if err != nil {
		return fmt.Errorf("Couldn't open the zip file for reading: %w", err)
	}

	if err := extractFromReader(&r.Reader, targetLocation); err != nil {
		return fmt.Errorf("Couldn't extract the data: %w", err)
	}

	defer r.Close()

	return nil
}

func UnarchiveReader(ra io.ReaderAt, size int64, targetLocation string) error {
	if err := os.MkdirAll(targetLocation, 0740); err != nil {
		return fmt.Errorf("Couldn't create the target location for the reader: %w", err)
	}

	zipReader, err := zip.NewReader(ra, size)

	if err != nil {
		return fmt.Errorf("Couldn't extract the data from the ReaderAt: %w", err)
	}

	if err := extractFromReader(zipReader, targetLocation); err != nil {
		return fmt.Errorf("Couldn't extract data from the UnarchiveReader: %w", err)
	}
	return nil
}

func extractFromReader(r *zip.Reader, targetLocation string) error {
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			newDir := filepath.Join(targetLocation, f.Name)

			if err := os.MkdirAll(newDir, 0740); err != nil {
				return fmt.Errorf("Couldn't create the new dir location: %w", err)
			}
			continue
		}
		newFilePath := filepath.Join(targetLocation, f.Name)

		newfp, err := os.Create(newFilePath)

		if err != nil {
			return fmt.Errorf("Problems creating the target file: %w", err)
		}

		defer newfp.Close()

		fileReader, err := f.Open()
		if err != nil {
			return fmt.Errorf("Couldn't read the compressed file: %w", err)
		}

		defer fileReader.Close()

		if _, err := io.Copy(newfp, fileReader); err != nil {
			return fmt.Errorf("Couldn't successfully write to the target file: %w", err)
		}

		if err := fileReader.Close(); err != nil {
			return fmt.Errorf("Problem closing the file reader: %w", err)
		}
	}

	return nil
}
