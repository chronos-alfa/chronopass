package crypt_test

import (
	"encoding/hex"
	"testing"

	crypt "github.com/chronos-alfa/chronopass/crypt"
)

func TestGenerateKey(t *testing.T) {
	expectedKey := "cfbb29497cb64358a4bb056a3557eb1d4c39aabfb046532fd6b931995bf0d992"
	key := crypt.GenerateKey([]byte("example"), []byte("salt"), 1000)
	if hex.EncodeToString(key) != expectedKey {
		t.Fatal("Couldn't generate the correct key")
	}
}

func TestEncryption(t *testing.T) {
	salt, err := crypt.GenerateSalt()
	if err != nil {
		t.Errorf("Couldn't generate salt: %v", err)
	}

	key := crypt.GenerateKey([]byte("example"), salt, 500)

	plainData := []byte("hello world")

	ciphertext, err := crypt.EncryptData(plainData, key)

	if err != nil {
		t.Errorf("Couldn't encrypt the data: %v", err)
	}

	decryptedData, err := crypt.DecryptData(ciphertext, key)

	if err != nil {
		t.Errorf("Couldn't decrypt the data: %v", err)
	}

	if string(plainData) != string(decryptedData) {
		t.Fatal("Decrypted data doesn't match with the original!")
	}
}
