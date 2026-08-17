package crypto

import (
	"testing"
	"time"
)

func TestClock(t *testing.T) {
	realClock := NewRealClock()
	if realClock.Now().IsZero() {
		t.Fatal("expected non-zero real clock time")
	}
	if realClock.Timestamp() == "" {
		t.Fatal("expected non-empty timestamp")
	}

	fixedTime := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	mockClock := NewMockClock(fixedTime)
	if mockClock.Now() != fixedTime {
		t.Fatalf("expected %v, got %v", fixedTime, mockClock.Now())
	}
	if mockClock.Timestamp() != "1786881600" {
		t.Fatalf("expected '1786881600', got %s", mockClock.Timestamp())
	}

	mockClock.Advance(10 * time.Second)
	if mockClock.Timestamp() != "1786881610" {
		t.Fatalf("expected '1786881610', got %s", mockClock.Timestamp())
	}
}

func TestSignature(t *testing.T) {
	signer := NewHMACSigner()

	// Validation
	_, err := signer.Sign("", "12345", "secret")
	if err == nil {
		t.Fatal("expected error on empty consumerID")
	}
	_, err = signer.Sign("consID", "", "secret")
	if err == nil {
		t.Fatal("expected error on empty timestamp")
	}
	_, err = signer.Sign("consID", "12345", "")
	if err == nil {
		t.Fatal("expected error on empty secretKey")
	}

	// Deterministic signature calculation test
	consID := "12345"
	timestamp := "1786881600"
	secretKey := "secret123"

	sig, err := signer.Sign(consID, timestamp, secretKey)
	if err != nil {
		t.Fatalf("unexpected sign error: %v", err)
	}
	if sig == "" {
		t.Fatal("expected non-empty signature")
	}

	// Verify idempotency
	sig2, err := signer.Sign(consID, timestamp, secretKey)
	if err != nil {
		t.Fatalf("unexpected sign error 2: %v", err)
	}
	if sig != sig2 {
		t.Fatalf("signatures do not match: %s vs %s", sig, sig2)
	}
}

func TestAESEncryptDecrypt(t *testing.T) {
	consID := "12345"
	secretKey := "secret123"
	timestamp := "1786881600"

	key, iv := DeriveKeyAndIV(consID, secretKey, timestamp)
	if len(key) != 32 {
		t.Fatalf("expected 32-byte key, got %d", len(key))
	}
	if len(iv) != 16 {
		t.Fatalf("expected 16-byte iv, got %d", len(iv))
	}

	plaintext := `{"peserta":{"nik":"1234567890123456","nama":"BUDI SANTOSO"}}`
	ciphertext, err := Encrypt([]byte(plaintext), key, iv)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	decrypted, err := Decrypt(ciphertext, key, iv)
	if err != nil {
		t.Fatalf("decryption failed: %v", err)
	}

	if string(decrypted) != plaintext {
		t.Fatalf("decrypted text mismatch:\nexpected: %s\ngot: %s", plaintext, string(decrypted))
	}
}

func TestLZStringCompressDecompress(t *testing.T) {
	testStrings := []string{
		"Hello, BPJS Web Service!",
		`{"metaData":{"code":"200","message":"Sukses"},"response":{"noKartu":"0001234567890"}}`,
		"Special medical diagnosa: Typhoid fever (A01.0), Diabetes Mellitus (E11.9), Hipertensi (I10)",
		"",
	}

	for _, original := range testStrings {
		compressed := Compress(original)
		decompressed, err := Decompress(compressed)
		if err != nil {
			t.Fatalf("decompression failed for '%s': %v", original, err)
		}
		if decompressed != original {
			t.Fatalf("decompress mismatch:\nexpected: %s\ngot: %s", original, decompressed)
		}
	}
}

func TestLZStringURICompressDecompress(t *testing.T) {
	testStrings := []string{
		"Hello, BPJS Web Service URI!",
		`{"metaData":{"code":"200","message":"Sukses"},"response":{"noKartu":"0001234567890"}}`,
		`{"peserta":{"nik":"3201010101010001","nama":"Dr. Ahmad Subari, Sp.PD"}}`,
	}

	for _, original := range testStrings {
		compressed := CompressToEncodedURIComponent(original)
		decompressed, err := DecompressFromEncodedURIComponent(compressed)
		if err != nil {
			t.Fatalf("URI decompression failed for '%s': %v", original, err)
		}
		if decompressed != original {
			t.Fatalf("URI decompress mismatch:\nexpected: %s\ngot: %s", original, decompressed)
		}
	}
}

func TestFullCryptoPipeline(t *testing.T) {
	consID := "99999"
	secretKey := "mysecretkey"
	timestamp := "1786881600"

	originalJSON := `{"peserta":{"noKartu":"0001112223334","nama":"SITI AMINAH","nik":"3201010101010001"}}`

	// 1. Compress with LZ-String
	compressed := Compress(originalJSON)

	// 2. Encrypt with AES-256-CBC
	key, iv := DeriveKeyAndIV(consID, secretKey, timestamp)
	cipherTextB64, err := Encrypt([]byte(compressed), key, iv)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	// 3. Decrypt and decompress pipeline
	resultBytes, err := DecryptAndDecompress(cipherTextB64, consID, secretKey, timestamp)
	if err != nil {
		t.Fatalf("DecryptAndDecompress failed: %v", err)
	}

	if string(resultBytes) != originalJSON {
		t.Fatalf("pipeline mismatch:\nexpected: %s\ngot: %s", originalJSON, string(resultBytes))
	}
}
