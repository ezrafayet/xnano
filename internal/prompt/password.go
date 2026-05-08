package prompt

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"
)

var (
	ErrPasswordMismatch = errors.New("passwords do not match")
	ErrEmptyPassword    = errors.New("password cannot be empty")
)

func ReadPassword(label string) ([]byte, error) {
	fmt.Print(label)
	pw, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return nil, fmt.Errorf("read password: %w", err)
	}
	if len(pw) == 0 {
		return nil, ErrEmptyPassword
	}
	return pw, nil
}

func ReadNewPassword() ([]byte, error) {
	pw1, err := ReadPassword("New password: ")
	if err != nil {
		return nil, err
	}
	pw2, err := ReadPassword("Confirm password: ")
	if err != nil {
		zeroBytes(pw1)
		return nil, err
	}
	if !bytes.Equal(pw1, pw2) {
		zeroBytes(pw1)
		zeroBytes(pw2)
		return nil, ErrPasswordMismatch
	}
	zeroBytes(pw2)
	return pw1, nil
}

func zeroBytes(in []byte) {
	for i := range in {
		in[i] = 0
	}
}
