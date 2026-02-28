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
