package crypt

import (
	"crypto/rand"
	"crypto/sha256"
	"io"
	"slices"
)

// GenerateSalt generates the salt for the encryption
func GenerateSalt() ([]byte, error) {
	salt := make([]byte, 256)
	_, err := io.ReadFull(rand.Reader, salt)

	if err != nil {
		return salt, err
	}

	return salt, nil
}

// GenerateKey generates the encryption key from the passphrase and salt
func GenerateKey(passphrase []byte, salt []byte, rounds int) []byte {
	data := slices.Concat(passphrase, salt)
	hashedData := sha256.Sum256(data)

	for range rounds {
		combined := slices.Concat(hashedData[:], salt)
		hashedData = sha256.Sum256(combined)
	}

	return hashedData[:]
}
