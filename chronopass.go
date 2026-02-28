package main

import (
	"fmt"
	"log"

	"github.com/chronos-alfa/chronopass/combine"
)

func main() {
	if err := combine.StoreFolder("./example", "stored.chpa", []byte("hello")); err != nil {
		log.Fatalln(err)
	}

	fmt.Println("All done")
}
