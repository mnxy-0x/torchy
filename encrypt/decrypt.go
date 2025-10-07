package encrypt

import (
	"fmt"
	"io"
	"os"

	"filippo.io/age"
)

func DecryptFile(srcFile, dstFile, passphrase string) error {
	in, err := os.Open(srcFile)
	if err != nil {
		return fmt.Errorf("failed to open encrypted file %w", err)
	}
	defer in.Close()

	out, err := os.Create(dstFile)
	if err != nil {
		return fmt.Errorf("failed to create output file %w", err)
	}
	defer out.Close()

	identity, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return fmt.Errorf("failed to create identity: %w", err)
	}

	r, err := age.Decrypt(in, identity)
	if err != nil {
		return fmt.Errorf("decryption failed (wrong passphrase?): %w", err)
	}

	if _, err := io.Copy(out, r); err != nil {
		return fmt.Errorf("failed to write decrypted data: %w", err)
	}
	return nil
}