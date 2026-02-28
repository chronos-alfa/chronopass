package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/chronos-alfa/chronopass/combine"
)

func askForPassword() string {
	fmt.Print("Input the passphrase: ")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}

func archiveFunc(args []string) error {
	archiveFlagset := flag.NewFlagSet("archive", flag.ExitOnError)
	archivePath := archiveFlagset.String("a", "", "Archive file location (.chpa file)")
	directory := archiveFlagset.String("d", "", "Directory to be archived")
	passphrase := archiveFlagset.String("p", "", "Passphrase")

	if err := archiveFlagset.Parse(args); err != nil {
		return fmt.Errorf("Archive command issue: %w", err)
	}

	if *archivePath == "" {
		return errors.New("Archive path must be filled in!")
	}

	if *directory == "" {
		return errors.New("Directory to be archived must be filled in!")
	}

	if *passphrase == "" {
		*passphrase = askForPassword()
	}

	if err := combine.StoreFolder(*directory, *archivePath, []byte(*passphrase)); err != nil {
		log.Fatalln(err)
	}

	fmt.Println("Archive complete!")

	return nil
}

func extractFunc(args []string) error {
	extractFlagset := flag.NewFlagSet("extract", flag.ExitOnError)
	archivePath := extractFlagset.String("a", "", "Archive file location (.chpa file)")
	directory := extractFlagset.String("d", "", "Target directory for the extraction")
	passphrase := extractFlagset.String("p", "", "Passphrase")

	if err := extractFlagset.Parse(args); err != nil {
		return fmt.Errorf("Archive command issue: %w", err)
	}

	if *archivePath == "" {
		return errors.New("Archive path must be filled in!")
	}

	if *directory == "" {
		return errors.New("Directory to be archived must be filled in!")
	}

	if *passphrase == "" {
		*passphrase = askForPassword()
	}

	if err := combine.ExtractFolder(*archivePath, *directory, []byte(*passphrase)); err != nil {
		return err
	}

	return nil
}

func printUsage(cmdName string) {
	fmt.Println("Usage:")
	fmt.Printf("%s <command> [args...]", cmdName)
	fmt.Println("Available commands:")
	fmt.Println("- archive (Archives the directory)")
	fmt.Println("- extract (Extracts the directory from the archive)")
	os.Exit(1)
}

func main() {
	arguments := os.Args

	if len(arguments) < 2 {
		printUsage(os.Args[0])
	}

	switch arguments[1] {
	case "archive":
		if err := archiveFunc(arguments[2:]); err != nil {
			log.Fatalln(err)
		}
	case "extract":
		if err := extractFunc(arguments[2:]); err != nil {
			log.Fatalln(err)
		}
	default:
		printUsage(os.Args[0])
	}

	fmt.Println("All done!")
}
