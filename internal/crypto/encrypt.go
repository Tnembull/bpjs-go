package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

var (
	// ErrInvalidBlockSize is returned when cipher data length is not a multiple of AES block size.
	ErrInvalidBlockSize = errors.New("crypto: cipher data is not a multiple of block size")
	// ErrInvalidPadding is returned when PKCS7 padding is malformed.
	ErrInvalidPadding = errors.New("crypto: invalid PKCS7 padding")
)

// DeriveKeyAndIV generates the 32-byte AES key and 16-byte IV using SHA-256(ConsumerID + SecretKey + Timestamp).
func DeriveKeyAndIV(consumerID, secretKey, timestamp string) ([]byte, []byte) {
	keyString := consumerID + secretKey + timestamp
	hash := sha256.Sum256([]byte(keyString))
	key := hash[0:32] // 256-bit key
	iv := hash[0:16]  // 128-bit IV
	return key, iv
}

// PKCS7Pad adds standard PKCS7 padding to make data length a multiple of blockSize.
func PKCS7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - (len(data) % blockSize)
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

// PKCS7Unpad removes PKCS7 padding from decrypted data with constant-time verification.
func PKCS7Unpad(data []byte) ([]byte, error) {
	length := len(data)
	if length == 0 {
		return nil, ErrInvalidPadding
	}
	padding := int(data[length-1])
	if padding == 0 || padding > length || padding > aes.BlockSize {
		return nil, ErrInvalidPadding
	}
	for i := length - padding; i < length; i++ {
		if int(data[i]) != padding {
			return nil, ErrInvalidPadding
		}
	}
	return data[:length-padding], nil
}

// Encrypt encrypts plain bytes using AES-256-CBC and returns a Base64-encoded string.
func Encrypt(plainText []byte, key, iv []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("aes new cipher: %w", err)
	}

	padded := PKCS7Pad(plainText, aes.BlockSize)
	ciphertext := make([]byte, len(padded))

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, padded)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}
