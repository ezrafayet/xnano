package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidHeader  = errors.New("invalid xnano header")
	ErrUnsupportedVer = errors.New("unsupported xnano version")
	ErrDecryptFailed  = errors.New("decrypt failed: wrong password or corrupted file")
)

const (
	magic     = "XNANO"
	version   = uint8(1)
	saltLen   = 16
	keyLen    = 32
	headerLen = 5 + 1 + 4 + 4 + 1 + 1 + 1
)

type KDFParams struct {
	Time    uint32
	Memory  uint32
	Threads uint8
}

func DefaultParams() KDFParams {
	return KDFParams{
		Time:    3,
		Memory:  64 * 1024,
		Threads: 4,
	}
}

func Encrypt(plaintext, password []byte) ([]byte, error) {
	params := DefaultParams()

	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("generate salt: %w", err)
	}

	key := deriveKey(password, salt, params)
	defer zeroBytes(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	out := make([]byte, 0, headerLen+len(salt)+len(nonce)+len(ciphertext))
	out = append(out, []byte(magic)...)
	out = append(out, version)

	timeBytes := make([]byte, 4)
	memBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(timeBytes, params.Time)
	binary.BigEndian.PutUint32(memBytes, params.Memory)
	out = append(out, timeBytes...)
	out = append(out, memBytes...)
	out = append(out, params.Threads)
	out = append(out, uint8(len(salt)))
	out = append(out, uint8(len(nonce)))

	out = append(out, salt...)
	out = append(out, nonce...)
	out = append(out, ciphertext...)

	return out, nil
}

func Decrypt(blob, password []byte) ([]byte, error) {
	if len(blob) < headerLen {
		return nil, ErrInvalidHeader
	}

	if string(blob[:len(magic)]) != magic {
		return nil, ErrInvalidHeader
	}

	if blob[len(magic)] != version {
		return nil, ErrUnsupportedVer
	}

	params := KDFParams{
		Time:    binary.BigEndian.Uint32(blob[6:10]),
		Memory:  binary.BigEndian.Uint32(blob[10:14]),
		Threads: blob[14],
	}
	sLen := int(blob[15])
	nLen := int(blob[16])
	if sLen <= 0 || nLen <= 0 {
		return nil, ErrInvalidHeader
	}

	if len(blob) < headerLen+sLen+nLen {
		return nil, ErrInvalidHeader
	}

	offset := headerLen
	salt := blob[offset : offset+sLen]
	offset += sLen
	nonce := blob[offset : offset+nLen]
	offset += nLen
	ciphertext := blob[offset:]
	if len(ciphertext) == 0 {
		return nil, ErrInvalidHeader
	}

	key := deriveKey(password, salt, params)
	defer zeroBytes(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}

	if len(nonce) != gcm.NonceSize() {
		return nil, ErrInvalidHeader
	}

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrDecryptFailed
	}

	return plaintext, nil
}

func deriveKey(password, salt []byte, params KDFParams) []byte {
	return argon2.IDKey(password, salt, params.Time, params.Memory, params.Threads, keyLen)
}

func zeroBytes(in []byte) {
	for i := range in {
		in[i] = 0
	}
}
