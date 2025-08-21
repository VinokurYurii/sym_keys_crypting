package processor

import "errors"

func Encrypt(data string) error {
	passPhrase, err := GetPassPhrase()

	if err != nil {
		return err
	}
	return errors.New("some error")
}
