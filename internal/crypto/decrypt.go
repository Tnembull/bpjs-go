package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
)

// Decrypt decrypts a Base64-encoded AES-256-CBC ciphertext and strips PKCS7 padding.
func Decrypt(cipherTextB64 string, key, iv []byte) ([]byte, error) {
	cipherData, err := base64.StdEncoding.DecodeString(cipherTextB64)
	if err != nil {
		return nil, fmt.Errorf("base64 decode: %w", err)
	}

	if len(cipherData) == 0 {
		return nil, fmt.Errorf("empty cipher data")
	}

	if len(cipherData)%aes.BlockSize != 0 {
		return nil, ErrInvalidBlockSize
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes new cipher: %w", err)
	}

	plainData := make([]byte, len(cipherData))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(plainData, cipherData)

	unpadded, err := PKCS7Unpad(plainData)
	if err != nil {
		return nil, fmt.Errorf("pkcs7 unpad: %w", err)
	}

	return unpadded, nil
}
