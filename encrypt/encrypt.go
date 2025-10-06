package encrypt

import (
	"fmt"
	"io"
	"os"

	"filippo.io/age"
)

// EncryptFile encrypts the input file and writes the encrypted data to the output file.
func EncryptFile(inFile, OutFile, passphrase string) error {
	in, err := os.Open(inFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer in.Close()

	out, err := os.Create(OutFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer out.Close()

	// Derive key from passphrase
	recipient, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return fmt.Errorf("failed to create recipient: %w", err)
	}

	// create writer(w) around (out) file, which encrypt any content copied into (out)
	w, err := age.Encrypt(out, recipient)
	if err != nil {
		return fmt.Errorf("failed to start encryption: %w", err)
	}

	if _, err := io.Copy(w, in); err != nil {
		return fmt.Errorf("failed to encrypt: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to finalize encryption: %w", err)
	}
	return nil
}

/*
fmt.Errorf("%w")

*/