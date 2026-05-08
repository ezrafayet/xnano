package main

import (
	"errors"
	"fmt"
	"os"

	"xnano/internal/app"
	"xnano/internal/crypto"
	"xnano/internal/editor"
	"xnano/internal/prompt"
)

func main() {
	if err := run(); err != nil {
		if errors.Is(err, app.ErrMissingPathArg) {
			fmt.Fprintln(os.Stderr, app.Usage)
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return app.ErrMissingPathArg
	}
	path := os.Args[1]
	if path == "" {
		return app.ErrMissingPathArg
	}

	content, password, err := loadOrInit(path)
	if err != nil {
		return err
	}
	defer zeroBytes(password)

	saveFn := func(text string) error {
		encrypted, err := crypto.Encrypt([]byte(text), password)
		if err != nil {
			return fmt.Errorf("encrypt file: %w", err)
		}
		if err := os.WriteFile(path, encrypted, 0o600); err != nil {
			return fmt.Errorf("write file: %w", err)
		}
		return nil
	}

	ed := editor.New(content, path, saveFn)
	if err := ed.Run(); err != nil {
		return err
	}

	return nil
}

func loadOrInit(path string) (string, []byte, error) {
	info, err := os.Stat(path)
	switch {
	case err == nil && !info.IsDir():
		return openExisting(path)
	case err == nil && info.IsDir():
		return "", nil, fmt.Errorf("%s is a directory", path)
	case errors.Is(err, os.ErrNotExist):
		pw, pwErr := prompt.ReadNewPassword()
		if pwErr != nil {
			return "", nil, pwErr
		}
		return "", pw, nil
	default:
		return "", nil, err
	}
}

func openExisting(path string) (string, []byte, error) {
	pw, err := prompt.ReadPassword("Password: ")
	if err != nil {
		return "", nil, err
	}

	blob, err := os.ReadFile(path)
	if err != nil {
		zeroBytes(pw)
		return "", nil, fmt.Errorf("read file: %w", err)
	}

	plaintext, err := crypto.Decrypt(blob, pw)
	if err != nil {
		zeroBytes(pw)
		return "", nil, err
	}

	return string(plaintext), pw, nil
}

func zeroBytes(in []byte) {
	for i := range in {
		in[i] = 0
	}
}
