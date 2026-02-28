/*
Combines compression/decompression with encryption
*/
package combine

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/chronos-alfa/chronopass/archiv"
	"github.com/chronos-alfa/chronopass/crypt"
)

// WriteCombined stores the salt and the encrypted zipdata in the writer
func WriteCombined(salt, encryptedZipdata []byte, wr io.Writer) error {
	if _, err := wr.Write(salt); err != nil {
		return fmt.Errorf("Couldn't store the salt: %w", err)
	}

	if _, err := wr.Write(encryptedZipdata); err != nil {
		return fmt.Errorf("Couldn't stored the zipped data: %w", err)
	}

	return nil
}

// ReadCombined reads the salt and encrypted zipdata from the reader
func ReadCombined(r io.Reader) (salt, encryptedZipdata []byte, err error) {
	salt = make([]byte, 256)
	if _, err := io.ReadFull(r, salt); err != nil {
		return salt, nil, fmt.Errorf("Couldn't read the salt from the archive: %w", err)
	}

	encryptedZipdata, err = io.ReadAll(r)

	if err != nil {
		return salt, encryptedZipdata, fmt.Errorf("Couldn't read the zipped data from the archive: %w", err)
	}

	return salt, encryptedZipdata, nil
}

// StoreFolder encrypts and stores the folder to the target archive
func StoreFolder(folderPath, targetArchive string, passphrase []byte) error {
	salt, err := crypt.GenerateSalt()

	if err != nil {
		return fmt.Errorf("Store Folder salt issue: %w", err)
	}

	key := crypt.GenerateKey(passphrase, salt, 1_000_000)

	var archiveBuffer bytes.Buffer

	if err := archiv.ArchiveFolder(folderPath, &archiveBuffer); err != nil {
		return fmt.Errorf("Store folder archive issue: %w", err)
	}

	zipdata, err := io.ReadAll(&archiveBuffer)

	if err != nil {
		return fmt.Errorf("Store folder read issue: %w", err)
	}

	fp, err := os.Create(targetArchive)
	if err != nil {
		return fmt.Errorf("Store folder create issue: %w", err)
	}

	defer fp.Close()

	encryptedData, err := crypt.EncryptData(zipdata, key)
	if err != nil {
		return fmt.Errorf("Store folder create issue: %w", err)
	}

	if err := WriteCombined(salt, encryptedData, fp); err != nil {
		return fmt.Errorf("Store folder write issue: %w", err)
	}

	if err := fp.Close(); err != nil {
		return fmt.Errorf("Store folder flush issue: %w", err)
	}

	return nil
}

// ExtractFolder extracts the data from the archive to the target folder
func ExtractFolder(archivePath, targetFolder string, passphrase []byte) error {
	r, err := os.Open(archivePath)

	if err != nil {
		return fmt.Errorf("Extract folder archive issue: %w", err)
	}

	defer r.Close()

	salt, encdata, err := ReadCombined(r)

	if err != nil {
		return fmt.Errorf("Extract folder read issue: %w", err)
	}

	key := crypt.GenerateKey(passphrase, salt, 1_000_000)

	decdata, err := crypt.DecryptData(encdata, key)

	if err != nil {
		return fmt.Errorf("Extract folder decryption issue: %w", err)
	}

	dataReader := bytes.NewReader(decdata)

	if err := archiv.UnarchiveReader(dataReader, int64(dataReader.Len()), targetFolder); err != nil {
		return fmt.Errorf("Error in the unarchive reader: %w", err)
	}

	return nil
}
