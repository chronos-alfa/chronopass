package main

import (
	"fmt"
	"log"

	"github.com/chronos-alfa/chronopass/combine"
)

func main() {
	passphrase := []byte("hello")
	if err := combine.StoreFolder("./example", "stored.chpa", passphrase); err != nil {
		log.Fatalln(err)
	}

	fmt.Println("Archive done")

	if err := combine.ExtractFolder("stored.chpa", "targetLoc", passphrase); err != nil {
		log.Fatalln(err)
	}
}
