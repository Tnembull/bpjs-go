package crypto

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

var (
	// ErrDecompression is returned when LZ-String decompression fails.
	ErrDecompression = errors.New("crypto: lz-string decompression failed")
)

const uriKeyStr = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+-="

var uriIndexMap map[byte]int

func init() {
	uriIndexMap = make(map[byte]int)
	for i := 0; i < len(uriKeyStr); i++ {
		uriIndexMap[uriKeyStr[i]] = i
	}
}

type lzData struct {
	val        int
	position   int
	index      int
	resetValue int
	length     int
	getNextVal func(int) int
}

func (d *lzData) readBits(n int) int {
	bits := 0
	maxpower := 1 << n
	power := 1
	for power != maxpower {
		resb := d.val & d.position
		d.position >>= 1
		if d.position == 0 {
			d.position = d.resetValue
			d.val = d.getNextVal(d.index)
			d.index++
		}
		if resb > 0 {
			bits |= power
		}
		power <<= 1
	}
	return bits
}

// Decompress decompresses a standard LZ-String compressed UTF-16 string.
func Decompress(compressed string) (string, error) {
	if compressed == "" {
		return "", nil
	}
	u16 := utf16.Encode([]rune(compressed))
	length := len(u16)
	return decompressCore(length, 32768, func(index int) int {
		if index < length {
			return int(u16[index])
		}
		return 0
	})
}

// DecompressFromEncodedURIComponent decompresses an LZ-String URI-encoded component string.
func DecompressFromEncodedURIComponent(input string) (string, error) {
	if input == "" {
		return "", nil
	}
	input = strings.ReplaceAll(input, " ", "+")
	length := len(input)
	return decompressCore(length, 32, func(index int) int {
		if index < length {
			if v, ok := uriIndexMap[input[index]]; ok {
				return v
			}
		}
		return 0
	})
}

func decompressCore(length int, resetValue int, getNextVal func(int) int) (string, error) {
	if length == 0 {
		return "", nil
	}

	data := &lzData{
		val:        getNextVal(0),
		position:   resetValue,
		index:      1,
		resetValue: resetValue,
		length:     length,
		getNextVal: getNextVal,
	}

	dictionary := make(map[int][]uint16)
	for i := 0; i < 3; i++ {
		dictionary[i] = []uint16{uint16(i)}
	}

	enlargeIn := 4
	dictSize := 4
	numBits := 3
	var entry []uint16
	var result []uint16

	bits := data.readBits(2)
	var c uint16
	switch bits {
	case 0:
		c = uint16(data.readBits(8))
	case 1:
		c = uint16(data.readBits(16))
	case 2:
		return "", nil
	}

	dictionary[3] = []uint16{c}
	w := []uint16{c}
	result = append(result, c)

	for {
		if data.index > length {
			return "", ErrDecompression
		}

		cCode := data.readBits(numBits)

		switch cCode {
		case 0:
			dictionary[dictSize] = []uint16{uint16(data.readBits(8))}
			dictSize++
			cCode = dictSize - 1
			enlargeIn--
		case 1:
			dictionary[dictSize] = []uint16{uint16(data.readBits(16))}
			dictSize++
			cCode = dictSize - 1
			enlargeIn--
		case 2:
			return string(utf16.Decode(result)), nil
		}

		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}

		if str, ok := dictionary[cCode]; ok {
			entry = str
		} else if cCode == dictSize {
			entry = append(append([]uint16(nil), w...), w[0])
		} else {
			return "", ErrDecompression
		}

		result = append(result, entry...)

		dictionary[dictSize] = append(append([]uint16(nil), w...), entry[0])
		dictSize++
		enlargeIn--

		w = entry

		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
	}
}

// DecryptAndDecompress performs full BPJS v2.0 decryption: AES-256-CBC decrypt followed by LZ-String decompress.
func DecryptAndDecompress(cipherTextB64, consumerID, secretKey, timestamp string) ([]byte, error) {
	key, iv := DeriveKeyAndIV(consumerID, secretKey, timestamp)
	decryptedBytes, err := Decrypt(cipherTextB64, key, iv)
	if err != nil {
		return nil, fmt.Errorf("aes decrypt: %w", err)
	}

	rawString := string(decryptedBytes)

	// Attempt URI-encoded LZ-String decompression first (standard BPJS WS v2.0)
	decompressedURI, errURI := DecompressFromEncodedURIComponent(rawString)
	if errURI == nil && decompressedURI != "" {
		return []byte(decompressedURI), nil
	}

	// Attempt standard LZ-String decompression fallback
	decompressed, err := Decompress(rawString)
	if err == nil && decompressed != "" {
		return []byte(decompressed), nil
	}

	// If already valid JSON (some mock/uncompressed endpoints), return as-is
	if strings.HasPrefix(strings.TrimSpace(rawString), "{") || strings.HasPrefix(strings.TrimSpace(rawString), "[") {
		return decryptedBytes, nil
	}

	if errURI != nil {
		return nil, fmt.Errorf("lz-string decompress: %w", errURI)
	}
	return decryptedBytes, nil
}
