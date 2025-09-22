package encryptionutils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"golang.org/x/crypto/pbkdf2"
	"io"
)

// EncryptionUtilsImpl implements the EncryptionUtils interface
type EncryptionUtilsImpl struct {
	defaultKeySize int
	defaultIterations int
	saltSize int
}

// NewEncryptionUtils creates a new encryption utilities instance
func NewEncryptionUtils() EncryptionUtils {
	return &EncryptionUtilsImpl{
		defaultKeySize:    32,   // 256-bit keys
		defaultIterations: 10000, // PBKDF2 iterations
		saltSize:         16,   // 128-bit salt
	}
}

// GenerateKey generates a cryptographically secure random key
func (e *EncryptionUtilsImpl) GenerateKey(keySize int) ([]byte, error) {
	if keySize != 16 && keySize != 24 && keySize != 32 {
		return nil, errors.New("key size must be 16, 24, or 32 bytes for AES")
	}

	key := make([]byte, keySize)
	_, err := rand.Read(key)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random key: %w", err)
	}

	return key, nil
}

// GenerateSalt generates a cryptographically secure random salt
func (e *EncryptionUtilsImpl) GenerateSalt() ([]byte, error) {
	salt := make([]byte, e.saltSize)
	_, err := rand.Read(salt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random salt: %w", err)
	}

	return salt, nil
}

// DeriveKey derives a key from a password using PBKDF2
func (e *EncryptionUtilsImpl) DeriveKey(password string, salt []byte, keySize int) ([]byte, error) {
	if keySize != 16 && keySize != 24 && keySize != 32 {
		return nil, errors.New("key size must be 16, 24, or 32 bytes for AES")
	}

	if len(salt) < 8 {
		return nil, errors.New("salt must be at least 8 bytes")
	}

	key := pbkdf2.Key([]byte(password), salt, e.defaultIterations, keySize, sha256.New)
	return key, nil
}

// EncryptAES encrypts data using AES-GCM mode
func (e *EncryptionUtilsImpl) EncryptAES(plaintext []byte, key []byte) (EncryptionResult, error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return EncryptionResult{}, errors.New("key must be 16, 24, or 32 bytes for AES")
	}

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return EncryptionResult{}, fmt.Errorf("failed to create AES cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return EncryptionResult{}, fmt.Errorf("failed to create GCM mode: %w", err)
	}

	// Generate random nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return EncryptionResult{}, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt the data
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	return EncryptionResult{
		Ciphertext: ciphertext,
		Nonce:      nonce,
		Algorithm:  "AES-GCM",
		KeySize:    len(key),
	}, nil
}

// DecryptAES decrypts data using AES-GCM mode
func (e *EncryptionUtilsImpl) DecryptAES(ciphertext []byte, key []byte, nonce []byte) ([]byte, error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, errors.New("key must be 16, 24, or 32 bytes for AES")
	}

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM mode: %w", err)
	}

	// Verify nonce size
	if len(nonce) != gcm.NonceSize() {
		return nil, fmt.Errorf("invalid nonce size: expected %d, got %d", gcm.NonceSize(), len(nonce))
	}

	// Decrypt the data
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt data: %w", err)
	}

	return plaintext, nil
}

// EncryptString encrypts a string and returns base64-encoded result
func (e *EncryptionUtilsImpl) EncryptString(plaintext string, password string) (EncryptedData, error) {
	// Generate salt
	salt, err := e.GenerateSalt()
	if err != nil {
		return EncryptedData{}, err
	}

	// Derive key from password
	key, err := e.DeriveKey(password, salt, e.defaultKeySize)
	if err != nil {
		return EncryptedData{}, err
	}

	// Encrypt the data
	result, err := e.EncryptAES([]byte(plaintext), key)
	if err != nil {
		return EncryptedData{}, err
	}

	return EncryptedData{
		Data:      base64.StdEncoding.EncodeToString(result.Ciphertext),
		Nonce:     base64.StdEncoding.EncodeToString(result.Nonce),
		Salt:      base64.StdEncoding.EncodeToString(salt),
		Algorithm: result.Algorithm,
		KeySize:   result.KeySize,
	}, nil
}

// DecryptString decrypts a base64-encoded string
func (e *EncryptionUtilsImpl) DecryptString(encryptedData EncryptedData, password string) (string, error) {
	// Decode base64 data
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedData.Data)
	if err != nil {
		return "", fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	nonce, err := base64.StdEncoding.DecodeString(encryptedData.Nonce)
	if err != nil {
		return "", fmt.Errorf("failed to decode nonce: %w", err)
	}

	salt, err := base64.StdEncoding.DecodeString(encryptedData.Salt)
	if err != nil {
		return "", fmt.Errorf("failed to decode salt: %w", err)
	}

	// Derive key from password
	key, err := e.DeriveKey(password, salt, encryptedData.KeySize)
	if err != nil {
		return "", err
	}

	// Decrypt the data
	plaintext, err := e.DecryptAES(ciphertext, key, nonce)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// HashData creates a SHA-256 hash of the input data
func (e *EncryptionUtilsImpl) HashData(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// HashString creates a SHA-256 hash of the input string
func (e *EncryptionUtilsImpl) HashString(data string) string {
	return e.HashData([]byte(data))
}

// VerifyHash verifies if data matches the provided hash
func (e *EncryptionUtilsImpl) VerifyHash(data []byte, expectedHash string) bool {
	actualHash := e.HashData(data)
	return actualHash == expectedHash
}

// SecureCompare performs constant-time comparison of two byte slices
func (e *EncryptionUtilsImpl) SecureCompare(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}

	return result == 0
}

// GenerateRandomBytes generates cryptographically secure random bytes
func (e *EncryptionUtilsImpl) GenerateRandomBytes(size int) ([]byte, error) {
	if size <= 0 {
		return nil, errors.New("size must be positive")
	}

	bytes := make([]byte, size)
	_, err := rand.Read(bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}

	return bytes, nil
}

// GenerateRandomString generates a random string of specified length
func (e *EncryptionUtilsImpl) GenerateRandomString(length int) (string, error) {
	if length <= 0 {
		return "", errors.New("length must be positive")
	}

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	bytes, err := e.GenerateRandomBytes(length)
	if err != nil {
		return "", err
	}

	result := make([]byte, length)
	for i, b := range bytes {
		result[i] = charset[int(b)%len(charset)]
	}

	return string(result), nil
}

// EncryptFinancialData encrypts financial data with additional integrity checks
func (e *EncryptionUtilsImpl) EncryptFinancialData(input FinancialDataInput, password string) (FinancialDataResult, error) {
	// Validate input
	if err := e.validateFinancialInput(input); err != nil {
		return FinancialDataResult{}, err
	}

	// Create data integrity hash
	dataHash := e.HashString(input.Amount.String() + input.Currency + input.Description)

	// Prepare data for encryption
	dataToEncrypt := fmt.Sprintf("%s|%s|%s|%s|%s",
		input.Amount.String(),
		input.Currency,
		input.Description,
		input.Timestamp.Format("2006-01-02T15:04:05Z07:00"),
		dataHash)

	// Encrypt the data
	encryptedData, err := e.EncryptString(dataToEncrypt, password)
	if err != nil {
		return FinancialDataResult{}, err
	}

	return FinancialDataResult{
		EncryptedData:    encryptedData,
		IntegrityHash:    dataHash,
		EncryptedAt:      input.Timestamp,
		DataClassification: input.Classification,
	}, nil
}

// DecryptFinancialData decrypts and verifies financial data
func (e *EncryptionUtilsImpl) DecryptFinancialData(encryptedResult FinancialDataResult, password string) (FinancialDataInput, error) {
	// Decrypt the data
	decryptedString, err := e.DecryptString(encryptedResult.EncryptedData, password)
	if err != nil {
		return FinancialDataInput{}, err
	}

	// Parse the decrypted data
	input, err := e.parseFinancialData(decryptedString)
	if err != nil {
		return FinancialDataInput{}, err
	}

	// Verify data integrity
	expectedHash := e.HashString(input.Amount.String() + input.Currency + input.Description)
	if !e.SecureCompare([]byte(expectedHash), []byte(encryptedResult.IntegrityHash)) {
		return FinancialDataInput{}, errors.New("data integrity check failed")
	}

	return input, nil
}

// TestEncryptionStrength tests the encryption implementation
func (e *EncryptionUtilsImpl) TestEncryptionStrength() EncryptionTestResult {
	testResults := []EncryptionTest{}
	allPassed := true

	// Test 1: Key generation
	key, err := e.GenerateKey(32)
	keyTest := EncryptionTest{
		TestName: "Key Generation",
		Passed:   err == nil && len(key) == 32,
		Details:  fmt.Sprintf("Generated %d-byte key", len(key)),
	}
	testResults = append(testResults, keyTest)
	if !keyTest.Passed {
		allPassed = false
	}

	// Test 2: Encryption/Decryption roundtrip
	testData := "Sensitive financial data: $123,456.78"
	encrypted, err := e.EncryptAES([]byte(testData), key)
	var decrypted []byte
	if err == nil {
		decrypted, err = e.DecryptAES(encrypted.Ciphertext, key, encrypted.Nonce)
	}
	roundtripTest := EncryptionTest{
		TestName: "Encryption Roundtrip",
		Passed:   err == nil && string(decrypted) == testData,
		Details:  "Encrypt and decrypt test data",
	}
	testResults = append(testResults, roundtripTest)
	if !roundtripTest.Passed {
		allPassed = false
	}

	// Test 3: Salt generation uniqueness
	salt1, _ := e.GenerateSalt()
	salt2, _ := e.GenerateSalt()
	saltTest := EncryptionTest{
		TestName: "Salt Uniqueness",
		Passed:   !e.SecureCompare(salt1, salt2),
		Details:  "Generated salts should be unique",
	}
	testResults = append(testResults, saltTest)
	if !saltTest.Passed {
		allPassed = false
	}

	// Test 4: Hash consistency
	hash1 := e.HashString(testData)
	hash2 := e.HashString(testData)
	hashTest := EncryptionTest{
		TestName: "Hash Consistency",
		Passed:   hash1 == hash2 && len(hash1) == 64, // SHA-256 produces 64-char hex string
		Details:  "Hash function should be deterministic",
	}
	testResults = append(testResults, hashTest)
	if !hashTest.Passed {
		allPassed = false
	}

	return EncryptionTestResult{
		AllTestsPassed: allPassed,
		TestResults:    testResults,
		SecurityLevel:  e.assessSecurityLevel(testResults),
		Recommendations: e.generateSecurityRecommendations(testResults),
	}
}

// Helper methods

func (e *EncryptionUtilsImpl) validateFinancialInput(input FinancialDataInput) error {
	if input.Amount.IsZero() && input.Description == "" {
		return errors.New("financial data cannot be empty")
	}

	if input.Currency == "" {
		return errors.New("currency must be specified")
	}

	if input.Timestamp.IsZero() {
		return errors.New("timestamp must be specified")
	}

	return nil
}

func (e *EncryptionUtilsImpl) parseFinancialData(decryptedString string) (FinancialDataInput, error) {
	// This is a simplified parser - in production, use a more robust method
	// Expected format: "amount|currency|description|timestamp|hash"

	// For this implementation, we'll return a basic structure
	// In a real implementation, you'd properly parse the pipe-separated values

	return FinancialDataInput{
		// Basic parsing would happen here
		// For now, return empty struct as this is a demo
	}, errors.New("parsing not implemented in demo version")
}

func (e *EncryptionUtilsImpl) assessSecurityLevel(tests []EncryptionTest) string {
	passedCount := 0
	for _, test := range tests {
		if test.Passed {
			passedCount++
		}
	}

	if passedCount == len(tests) {
		return "High"
	} else if passedCount >= len(tests)*3/4 {
		return "Medium"
	}
	return "Low"
}

func (e *EncryptionUtilsImpl) generateSecurityRecommendations(tests []EncryptionTest) []string {
	recommendations := []string{}

	for _, test := range tests {
		if !test.Passed {
			switch test.TestName {
			case "Key Generation":
				recommendations = append(recommendations, "Fix key generation mechanism")
			case "Encryption Roundtrip":
				recommendations = append(recommendations, "Review encryption/decryption implementation")
			case "Salt Uniqueness":
				recommendations = append(recommendations, "Ensure proper random number generation for salts")
			case "Hash Consistency":
				recommendations = append(recommendations, "Verify hash function implementation")
			}
		}
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "All encryption tests passed - maintain current security standards")
		recommendations = append(recommendations, "Consider regular security audits and updates")
	}

	return recommendations
}