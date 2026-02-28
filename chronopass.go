package main

import (
	"log"
	"os"

	"github.com/chronos-alfa/chronopass/archiv"
)

func main() {

	fp, err := os.Create("myexample.zip")

	if err != nil {
		log.Fatalln(err)
	}

	defer fp.Close()

	if err := archiv.ArchiveFolder("example", fp); err != nil {
		log.Fatalln(err)
	}

	if err := fp.Close(); err != nil {
		log.Fatalln(err)
	}

	if err := archiv.UnarchiveZip("myexample.zip", "./targetLoc"); err != nil {
		log.Fatalln(err)
	}
}
