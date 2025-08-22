package processor

import (
	"crypto/rand"
	"errors"
)

func Encrypt(data string) error {
	passPhrase, err := GetPassPhrase()

	if err != nil {
		return err
	}
	return errors.New("some error")
}

func makeSalt() ([]byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	return salt, nil
}
