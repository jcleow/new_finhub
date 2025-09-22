package encryptionutils

import (
	"github.com/shopspring/decimal"
	"time"
)

// EncryptionResult represents the result of encryption operations
type EncryptionResult struct {
	Ciphertext []byte
	Nonce      []byte
	Algorithm  string
	KeySize    int
}

// EncryptedData represents encrypted data with metadata
type EncryptedData struct {
	Data      string // Base64-encoded ciphertext
	Nonce     string // Base64-encoded nonce
	Salt      string // Base64-encoded salt
	Algorithm string
	KeySize   int
}

// FinancialDataInput represents financial data for encryption
type FinancialDataInput struct {
	Amount         decimal.Decimal
	Currency       string
	Description    string
	Timestamp      time.Time
	Classification string // PUBLIC, INTERNAL, CONFIDENTIAL, RESTRICTED
}

// FinancialDataResult represents encrypted financial data
type FinancialDataResult struct {
	EncryptedData      EncryptedData
	IntegrityHash      string
	EncryptedAt        time.Time
	DataClassification string
}

// EncryptionTest represents a single encryption test
type EncryptionTest struct {
	TestName string
	Passed   bool
	Details  string
}

// EncryptionTestResult represents the result of encryption strength testing
type EncryptionTestResult struct {
	AllTestsPassed  bool
	TestResults     []EncryptionTest
	SecurityLevel   string // High, Medium, Low
	Recommendations []string
}

// EncryptionUtils interface defines the public API for encryption utilities
type EncryptionUtils interface {
	// GenerateKey generates a cryptographically secure random key
	GenerateKey(keySize int) ([]byte, error)

	// GenerateSalt generates a cryptographically secure random salt
	GenerateSalt() ([]byte, error)

	// DeriveKey derives a key from a password using PBKDF2
	DeriveKey(password string, salt []byte, keySize int) ([]byte, error)

	// EncryptAES encrypts data using AES-GCM mode
	EncryptAES(plaintext []byte, key []byte) (EncryptionResult, error)

	// DecryptAES decrypts data using AES-GCM mode
	DecryptAES(ciphertext []byte, key []byte, nonce []byte) ([]byte, error)

	// EncryptString encrypts a string and returns base64-encoded result
	EncryptString(plaintext string, password string) (EncryptedData, error)

	// DecryptString decrypts a base64-encoded string
	DecryptString(encryptedData EncryptedData, password string) (string, error)

	// HashData creates a SHA-256 hash of the input data
	HashData(data []byte) string

	// HashString creates a SHA-256 hash of the input string
	HashString(data string) string

	// VerifyHash verifies if data matches the provided hash
	VerifyHash(data []byte, expectedHash string) bool

	// SecureCompare performs constant-time comparison of two byte slices
	SecureCompare(a, b []byte) bool

	// GenerateRandomBytes generates cryptographically secure random bytes
	GenerateRandomBytes(size int) ([]byte, error)

	// GenerateRandomString generates a random string of specified length
	GenerateRandomString(length int) (string, error)

	// EncryptFinancialData encrypts financial data with additional integrity checks
	EncryptFinancialData(input FinancialDataInput, password string) (FinancialDataResult, error)

	// DecryptFinancialData decrypts and verifies financial data
	DecryptFinancialData(encryptedResult FinancialDataResult, password string) (FinancialDataInput, error)

	// TestEncryptionStrength tests the encryption implementation
	TestEncryptionStrength() EncryptionTestResult
}