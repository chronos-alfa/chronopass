package crypt_test

import (
	"encoding/hex"
	"testing"

	crypt "github.com/chronos-alfa/chronopass/crypt"
)

func TestGenerateKey(t *testing.T) {
	key := crypt.GenerateKey([]byte("example"), []byte("salt"), 1000)
	if hex.EncodeToString(key) != "9899703ea190816f513143cb5fe71d93bea4e9cc0c7b2a5ab5ded2160b233049" {
		t.Error("Couldn't generate the correct key")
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
