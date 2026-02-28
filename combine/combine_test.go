package combine_test

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/chronos-alfa/chronopass/combine"
	"github.com/chronos-alfa/chronopass/crypt"
)

func TestPackaging(t *testing.T) {
	data := []byte("Sample data")

	salt, err := crypt.GenerateSalt()
	fmt.Println("A:", hex.EncodeToString(salt))

	if err != nil {
		t.Fatal(err)
	}

	var buffer bytes.Buffer

	if err := combine.WriteCombined(salt, data, &buffer); err != nil {
		t.Fatal(err)
	}

	r := bufio.NewReader(&buffer)

	extractedSalt, extractedData, err := combine.ReadCombined(r)
	fmt.Println("B:", hex.EncodeToString(extractedSalt))

	if err != nil {
		t.Fatal(err)
	}

	if hex.EncodeToString(salt) != hex.EncodeToString(extractedSalt) {
		t.Fatal("Extracted salt is not the same as the original salt")
	}

	if string(data) != string(extractedData) {
		t.Fatal("Extracted data is not the same as the original data")
	}
}
