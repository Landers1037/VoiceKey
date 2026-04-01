package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"hash"
	"math"

	"golang.org/x/crypto/pbkdf2"
)

type PasswordGenerator struct {
	salt       []byte
	iterations int
	hashFunc   func() hash.Hash
	hashName   string
}

func NewPasswordGenerator(salt []byte, iterations int, shaBits int) *PasswordGenerator {
	if len(salt) == 0 {
		salt = []byte("voicekey-default-salt")
	}
	if iterations <= 0 {
		iterations = 100000
	}

	var hashFunc func() hash.Hash
	var hashName string
	switch shaBits {
	case 384:
		hashFunc = sha512.New384
		hashName = "SHA-384"
	case 512:
		hashFunc = sha512.New
		hashName = "SHA-512"
	default:
		hashFunc = sha256.New
		hashName = "SHA-256"
	}

	return &PasswordGenerator{
		salt:       salt,
		iterations: iterations,
		hashFunc:   hashFunc,
		hashName:   hashName,
	}
}

func (pg *PasswordGenerator) DeriveKey(feature []float64, keyLen int) []byte {
	featureBytes := make([]byte, len(feature)*8)
	for i, v := range feature {
		binary.LittleEndian.PutUint64(featureBytes[i*8:], math.Float64bits(v))
	}

	key := pbkdf2.Key(featureBytes, pg.salt, pg.iterations, keyLen, pg.hashFunc)
	return key
}

func (pg *PasswordGenerator) GeneratePassword(feature []float64, length int) (string, error) {
	if length < 16 || length > 128 {
		return "", fmt.Errorf("password length must be between 16 and 128")
	}

	key := pg.DeriveKey(feature, 64)

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+[]{}|;:,.<>?"
	password := make([]byte, length)

	h := hmac.New(sha512.New, key)
	for i := 0; i < length; i++ {
		h.Write([]byte{byte(i)})
		idx := h.Sum(nil)[0] % byte(len(charset))
		password[i] = charset[idx]
		h.Reset()
	}

	return string(password), nil
}

func (pg *PasswordGenerator) GenerateHexKey(feature []float64, bits int) (string, error) {
	if bits%8 != 0 || bits < 128 || bits > 512 {
		return "", fmt.Errorf("key bits must be multiple of 8 between 128 and 512")
	}

	key := pg.DeriveKey(feature, bits/8)
	return fmt.Sprintf("%x", key), nil
}

func (pg *PasswordGenerator) GeneratePassphrase(feature []float64, words int) (string, error) {
	if words < 6 || words > 24 {
		return "", fmt.Errorf("word count must be between 6 and 24")
	}

	key := pg.DeriveKey(feature, 64)

	wordList := []string{
		"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel",
		"india", "juliet", "kilo", "lima", "mike", "november", "oscar", "papa",
		"quebec", "romeo", "sierra", "tango", "uniform", "victor", "whiskey", "xray",
		"yankee", "zulu", "zero", "one", "two", "three", "four", "five",
		"six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen",
		"amber", "azure", "black", "blue", "coral", "cyan", "gold", "gray",
		"green", "ivory", "jade", "khaki", "lilac", "lime", "maple", "navy",
		"olive", "pearl", "plum", "red", "rose", "ruby", "sand", "silver",
		"steel", "teal", "violet", "white", "yellow", "storm", "cloud", "rain",
	}

	h := hmac.New(sha512.New, key)
	passphrase := make([]string, words)

	for i := 0; i < words; i++ {
		h.Write([]byte{byte(i)})
		idx := binary.BigEndian.Uint64(h.Sum(nil)[:8]) % uint64(len(wordList))
		passphrase[i] = wordList[idx]
		h.Reset()
	}

	result := ""
	for i, w := range passphrase {
		if i > 0 {
			result += "-"
		}
		result += w
	}
	return result, nil
}

func (pg *PasswordGenerator) HashName() string {
	return pg.hashName
}

func (pg *PasswordGenerator) Iterations() int {
	return pg.iterations
}
