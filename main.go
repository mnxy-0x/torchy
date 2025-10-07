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
	encryptFlag := flag.Bool("e", false, "Encrypt File")
	decryptFlag := flag.Bool("d", false, "Decrypt a file")
	filePath := flag.String("f", "", "path to file")
	flag.Parse()

	// check required flags are used(e | d), bool_ptrs are false(default_value==NOT_USED)
	if !*encryptFlag && !*decryptFlag {
		printUsage()
		os.Exit(1)
	}

	// check flag (-f) string_ptr is not empty
	if *filePath == "" {
		fmt.Println("Error: -f <file> is required")
		printUsage()
		os.Exit(1)
	}

	// check provided file_path is already existed
	if _, err := os.Stat(*filePath); err != nil {
		fmt.Printf("Error: file %s not found\n", *filePath)
		os.Exit(1)
	}

	passphrase, err := readPassword()
	if err != nil {
		fmt.Printf("Error reading passphrase: %v\n", err)
		os.Exit(1)
	}

	var errOp error
	if *encryptFlag {
		outputFile := *filePath + ".age"
		fmt.Println("Encrypting...")
		errOp := encrypt.EncryptFile(*filePath, outputFile, passphrase)
		if errOp == nil {
			fmt.Printf("saved as: %s\n", outputFile)
		}
	} else if *decryptFlag {
		outputFile := strings.TrimSuffix(*filePath, ".age")
		if outputFile == *filePath {
			outputFile += ".decrypted"
		}
		fmt.Println("Decrypting...")
		errOp = encrypt.DecryptFile(*filePath, outputFile, passphrase)
		if errOp == nil {
			fmt.Printf("Saved as: %s\n", outputFile)
		}
	}

	if errOp != nil {
		fmt.Printf("Error: %v\n", errOp)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println(" torchy -e -f <file>		# Encrypt file -> file.age")
	fmt.Println(" torchy -d -f <file>		# Decrypt file.age -> file")
}

func readPassword() (string, error) {
	fmt.Print("Passphrase: ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	return strings.TrimSpace(line), err
}

/*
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
	*/


/*
My_Notices:
- main func is the only that can use => os.Exit(1)
- all helper methods send real error to main, and inside main it wrapped with user-friendly string error

*/