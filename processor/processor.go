package processor

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

func GetPassPhrase() ([]byte, error) {
	println("Enter passphrase:")
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))

	if err != nil {
		return nil, fmt.Errorf("failed to grab passphrase: %w", err)
	}
	passPhrase, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return nil, fmt.Errorf("failed to grab passphrase: %w", err)
	}

	defer term.Restore(int(os.Stdin.Fd()), oldState)

	return passPhrase, nil
}
