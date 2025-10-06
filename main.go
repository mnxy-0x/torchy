package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"torchy_s/encrypt"
)

func main() {

	// CLI
	var inputFile string
	flag.StringVar(&inputFile, "f", "", "Path to file to send (required)")
	flag.Parse()

	// if no file inserted
	if inputFile == "" {
		fmt.Println("Usage: torchy -f <file>")
		os.Exit(1)
	}

	// if wrong file inserted
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		fmt.Printf("Error: file %s not found\n", inputFile)
		os.Exit(1)
	}

	fmt.Print("enter passphrase (will not echo):")
	passphrase, err := readPassword()
	if err != nil {
		fmt.Printf("Error reading passphrase: %v\n", err)
		os.Exit(1)
	}

	outputFile := inputFile + ".age"
	fmt.Println("\n Encrypting file...")
	err = encrypt.EncryptFile(inputFile, outputFile, passphrase)
	if err != nil {
		fmt.Printf("Encryption failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Encrypted file saved as: %s\n", outputFile)
	fmt.Println("Next: Now you can share this file securely")


}

func readPassword() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	bytes, err := reader.ReadBytes('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(bytes)), nil
}