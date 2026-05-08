package crypto

import (
	"errors"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	password := []byte("correct horse battery staple")
	plaintext := []byte("hello xnano\nthis is encrypted\n")

	blob, err := Encrypt(plaintext, password)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	got, err := Decrypt(blob, password)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	if string(got) != string(plaintext) {
		t.Fatalf("round-trip mismatch: got %q want %q", string(got), string(plaintext))
	}
}

func TestDecryptWrongPasswordFails(t *testing.T) {
	blob, err := Encrypt([]byte("secret"), []byte("pw1"))
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	_, err = Decrypt(blob, []byte("pw2"))
	if !errors.Is(err, ErrDecryptFailed) {
		t.Fatalf("expected ErrDecryptFailed, got %v", err)
	}
}

func TestDecryptCorruptedCiphertextFails(t *testing.T) {
	blob, err := Encrypt([]byte("secret"), []byte("pw"))
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	blob[len(blob)-1] ^= 0xFF

	_, err = Decrypt(blob, []byte("pw"))
	if !errors.Is(err, ErrDecryptFailed) {
		t.Fatalf("expected ErrDecryptFailed, got %v", err)
	}
}

func TestHeaderVersionValidation(t *testing.T) {
	blob, err := Encrypt([]byte("secret"), []byte("pw"))
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	blob[0] = 'Z'
	_, err = Decrypt(blob, []byte("pw"))
	if !errors.Is(err, ErrInvalidHeader) {
		t.Fatalf("expected ErrInvalidHeader, got %v", err)
	}

	blob, err = Encrypt([]byte("secret"), []byte("pw"))
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	blob[len(magic)] = 99

	_, err = Decrypt(blob, []byte("pw"))
	if !errors.Is(err, ErrUnsupportedVer) {
		t.Fatalf("expected ErrUnsupportedVer, got %v", err)
	}
}
