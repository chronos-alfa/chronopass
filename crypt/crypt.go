/*
Crypt package can do basic encryption/decryption with AES and uses GCM
*/
package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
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

// EncryptData encrypts the data with the specified key
func EncryptData(data []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, fmt.Errorf("Couldn't create the cipher block: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)

	if err != nil {
		return nil, fmt.Errorf("Couldn't create the GCM: %w", err)
	}

	nonce := make([]byte, aesGCM.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("Couldn't fill the nonce: %w", err)
	}

	dataBlock := aesGCM.Seal(nonce, nonce, data, nil)

	return dataBlock, nil
}

// DecryptData decrypts the data with the key
func DecryptData(data []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, fmt.Errorf("Couldn't create the cipher block: %w", err)
	}

	aesGcm, err := cipher.NewGCM(block)

	if err != nil {
		return nil, fmt.Errorf("Couldn't create the GCM: %w", err)
	}

	nonceSize := aesGcm.NonceSize()

	if len(data) < nonceSize {
		return nil, fmt.Errorf("Ciphertext too short!")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]

	plaintext, err := aesGcm.Open(nil, nonce, ciphertext, nil)

	if err != nil {
		return nil, fmt.Errorf("Couldn't decrypt the data: %w", err)
	}

	return plaintext, nil
}
