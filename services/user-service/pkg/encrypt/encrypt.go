package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
)

var encryptionKey = []byte("0123456789abcdef0123456789abcdef")

func EncryptInt(value int) ([]byte, error) {
	plaintext := make([]byte, 8)
	binary.BigEndian.PutUint64(plaintext, uint64(value))

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return nil, err
	}

	ciphertext := make([]byte, aes.BlockSize+len(plaintext))
	iv := ciphertext[:aes.BlockSize]

	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}

	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], plaintext)

	return ciphertext, nil
}

func DecryptInt(ciphertext []byte) (int, error) {
	if len(ciphertext) < aes.BlockSize {
		return 0, errors.New("ciphertext too short")
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return 0, err
	}

	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]

	stream := cipher.NewCFBDecrypter(block, iv)
	stream.XORKeyStream(ciphertext, ciphertext)

	value := binary.BigEndian.Uint64(ciphertext)
	return int(value), nil
}
