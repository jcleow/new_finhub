package encryptionutils_test

import (
	"bytes"
	"crypto/rand"
	"testing"

	encryptionutils "encryption-utils/src"
)

// TestAESEncryptionDecryption tests AES-256 encryption and decryption
func TestAESEncryptionDecryption(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	testCases := []struct {
		name      string
		plaintext string
		keySize   int
	}{
		{
			name:      "Short text",
			plaintext: "Hello, World!",
			keySize:   32, // AES-256
		},
		{
			name:      "Financial data",
			plaintext: `{"cpf_balance": 125000.50, "salary": 8000, "age": 35}`,
			keySize:   32,
		},
		{
			name:      "Personal information",
			plaintext: "NRIC: S1234567A, Name: John Doe, DOB: 1985-01-01",
			keySize:   32,
		},
		{
			name:      "Large text block",
			plaintext: "Lorem ipsum dolor sit amet, consectetur adipiscing elit. " +
					  "Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. " +
					  "Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris.",
			keySize:   32,
		},
		{
			name:      "Empty string",
			plaintext: "",
			keySize:   32,
		},
		{
			name:      "Special characters",
			plaintext: "Special chars: !@#$%^&*()_+-=[]{}|;:,.<>?",
			keySize:   32,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Generate random key
			key := make([]byte, tc.keySize)
			_, err := rand.Read(key)
			if err != nil {
				t.Fatalf("Failed to generate key: %v", err)
			}

			// Encrypt
			encrypted, err := encryptor.EncryptAES([]byte(tc.plaintext), key)
			if err != nil {
				t.Fatalf("Encryption failed: %v", err)
			}

			// Verify encrypted data is different from plaintext
			if bytes.Equal(encrypted, []byte(tc.plaintext)) {
				t.Error("Encrypted data should not equal plaintext")
			}

			// Decrypt
			decrypted, err := encryptor.DecryptAES(encrypted, key)
			if err != nil {
				t.Fatalf("Decryption failed: %v", err)
			}

			// Verify decrypted matches original
			if string(decrypted) != tc.plaintext {
				t.Errorf("Decrypted text '%s' does not match original '%s'",
					string(decrypted), tc.plaintext)
			}
		})
	}
}

// TestKeyGeneration tests secure key generation
func TestKeyGeneration(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	testCases := []struct {
		name    string
		keySize int
	}{
		{"AES-128", 16},
		{"AES-192", 24},
		{"AES-256", 32},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			key, err := encryptor.GenerateKey(tc.keySize)
			if err != nil {
				t.Fatalf("Key generation failed: %v", err)
			}

			if len(key) != tc.keySize {
				t.Errorf("Expected key size %d, got %d", tc.keySize, len(key))
			}

			// Generate another key and verify they're different
			key2, err := encryptor.GenerateKey(tc.keySize)
			if err != nil {
				t.Fatalf("Second key generation failed: %v", err)
			}

			if bytes.Equal(key, key2) {
				t.Error("Generated keys should be different")
			}
		})
	}
}

// TestPasswordHashing tests secure password hashing with bcrypt
func TestPasswordHashing(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	testCases := []struct {
		name     string
		password string
		cost     int
	}{
		{
			name:     "Simple password",
			password: "password123",
			cost:     12,
		},
		{
			name:     "Complex password",
			password: "MyC0mpl3x!P@ssw0rd#2024",
			cost:     12,
		},
		{
			name:     "Singapore NRIC format",
			password: "S1234567A!secure",
			cost:     12,
		},
		{
			name:     "Long password",
			password: "ThisIsAVeryLongPasswordThatContainsMultipleWordsAndSpecialCharacters!@#$%",
			cost:     10, // Lower cost for long password test
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Hash password
			hashedPassword, err := encryptor.HashPassword(tc.password, tc.cost)
			if err != nil {
				t.Fatalf("Password hashing failed: %v", err)
			}

			// Verify hash is different from password
			if hashedPassword == tc.password {
				t.Error("Hashed password should not equal original password")
			}

			// Verify password
			isValid, err := encryptor.VerifyPassword(tc.password, hashedPassword)
			if err != nil {
				t.Fatalf("Password verification failed: %v", err)
			}

			if !isValid {
				t.Error("Password verification should succeed")
			}

			// Test wrong password
			wrongPassword := tc.password + "wrong"
			isValid, err = encryptor.VerifyPassword(wrongPassword, hashedPassword)
			if err != nil {
				t.Fatalf("Wrong password verification failed: %v", err)
			}

			if isValid {
				t.Error("Wrong password verification should fail")
			}
		})
	}
}

// TestKeyDerivation tests key derivation from passwords
func TestKeyDerivation(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	testCases := []struct {
		name       string
		password   string
		salt       []byte
		keyLength  int
		iterations int
	}{
		{
			name:       "Standard derivation",
			password:   "userpassword123",
			salt:       []byte("randomsalt12345"),
			keyLength:  32,
			iterations: 100000,
		},
		{
			name:       "High iteration count",
			password:   "securepassword",
			salt:       []byte("longsaltvalue123456789"),
			keyLength:  32,
			iterations: 200000,
		},
		{
			name:       "Different key length",
			password:   "anotherpassword",
			salt:       []byte("saltyvalue"),
			keyLength:  16,
			iterations: 100000,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			derivedKey, err := encryptor.DeriveKey(tc.password, tc.salt, tc.keyLength, tc.iterations)
			if err != nil {
				t.Fatalf("Key derivation failed: %v", err)
			}

			if len(derivedKey) != tc.keyLength {
				t.Errorf("Expected derived key length %d, got %d", tc.keyLength, len(derivedKey))
			}

			// Derive again with same parameters - should get same result
			derivedKey2, err := encryptor.DeriveKey(tc.password, tc.salt, tc.keyLength, tc.iterations)
			if err != nil {
				t.Fatalf("Second key derivation failed: %v", err)
			}

			if !bytes.Equal(derivedKey, derivedKey2) {
				t.Error("Key derivation should be deterministic")
			}

			// Different salt should produce different key
			differentSalt := append(tc.salt, []byte("different")...)
			derivedKey3, err := encryptor.DeriveKey(tc.password, differentSalt, tc.keyLength, tc.iterations)
			if err != nil {
				t.Fatalf("Third key derivation failed: %v", err)
			}

			if bytes.Equal(derivedKey, derivedKey3) {
				t.Error("Different salt should produce different derived key")
			}
		})
	}
}

// TestEncryptDecryptWithPassword tests password-based encryption
func TestEncryptDecryptWithPassword(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	testCases := []struct {
		name      string
		plaintext string
		password  string
	}{
		{
			name:      "Financial data encryption",
			plaintext: `{"account": "OA", "balance": 125000.50, "last_updated": "2024-01-01"}`,
			password:  "SecureFinancial!Pass123",
		},
		{
			name:      "Personal information",
			plaintext: "NRIC: S1234567A, Phone: +65 9123 4567, Address: 123 Orchard Road",
			password:  "MyPersonalData@2024!",
		},
		{
			name:      "Transaction record",
			plaintext: "TXN-ID: 12345, Amount: $1500.00, Date: 2024-01-15, Type: CPF_CONTRIBUTION",
			password:  "TransactionSecurity#789",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Encrypt with password
			encrypted, salt, err := encryptor.EncryptWithPassword([]byte(tc.plaintext), tc.password)
			if err != nil {
				t.Fatalf("Password-based encryption failed: %v", err)
			}

			// Verify encrypted data is different
			if bytes.Equal(encrypted, []byte(tc.plaintext)) {
				t.Error("Encrypted data should not equal plaintext")
			}

			// Decrypt with password
			decrypted, err := encryptor.DecryptWithPassword(encrypted, tc.password, salt)
			if err != nil {
				t.Fatalf("Password-based decryption failed: %v", err)
			}

			// Verify decrypted matches original
			if string(decrypted) != tc.plaintext {
				t.Errorf("Decrypted text does not match original")
			}

			// Test wrong password
			wrongPassword := tc.password + "wrong"
			_, err = encryptor.DecryptWithPassword(encrypted, wrongPassword, salt)
			if err == nil {
				t.Error("Decryption with wrong password should fail")
			}
		})
	}
}

// TestSecureRandom tests secure random number generation
func TestSecureRandom(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	testCases := []struct {
		name   string
		length int
	}{
		{"Short random", 8},
		{"Medium random", 32},
		{"Long random", 128},
		{"Single byte", 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			random1, err := encryptor.GenerateSecureRandom(tc.length)
			if err != nil {
				t.Fatalf("Secure random generation failed: %v", err)
			}

			if len(random1) != tc.length {
				t.Errorf("Expected random length %d, got %d", tc.length, len(random1))
			}

			// Generate another and verify they're different
			random2, err := encryptor.GenerateSecureRandom(tc.length)
			if err != nil {
				t.Fatalf("Second random generation failed: %v", err)
			}

			if bytes.Equal(random1, random2) {
				t.Error("Sequential random generations should produce different results")
			}
		})
	}
}

// TestDataIntegrity tests data integrity verification
func TestDataIntegrity(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	testData := []string{
		"Financial calculation result: CPF contribution = $1850.00",
		`{"user_id": "12345", "cpf_oa": 125000, "cpf_sa": 85000, "cpf_ma": 45000}`,
		"Transaction audit log: User accessed projection at 2024-01-15 14:30:00",
	}

	for i, data := range testData {
		t.Run(fmt.Sprintf("Data integrity test %d", i+1), func(t *testing.T) {
			// Generate hash
			hash, err := encryptor.GenerateHash([]byte(data))
			if err != nil {
				t.Fatalf("Hash generation failed: %v", err)
			}

			// Verify hash
			isValid, err := encryptor.VerifyHash([]byte(data), hash)
			if err != nil {
				t.Fatalf("Hash verification failed: %v", err)
			}

			if !isValid {
				t.Error("Hash verification should succeed for original data")
			}

			// Test with modified data
			modifiedData := data + " modified"
			isValid, err = encryptor.VerifyHash([]byte(modifiedData), hash)
			if err != nil {
				t.Fatalf("Modified data hash verification failed: %v", err)
			}

			if isValid {
				t.Error("Hash verification should fail for modified data")
			}
		})
	}
}

// TestEncryptionKeyRotation tests key rotation functionality
func TestEncryptionKeyRotation(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	plaintext := "Sensitive financial data that needs key rotation"

	// Encrypt with original key
	key1 := make([]byte, 32)
	rand.Read(key1)

	encrypted1, err := encryptor.EncryptAES([]byte(plaintext), key1)
	if err != nil {
		t.Fatalf("Initial encryption failed: %v", err)
	}

	// Rotate to new key
	key2 := make([]byte, 32)
	rand.Read(key2)

	// Re-encrypt with new key
	decrypted, err := encryptor.DecryptAES(encrypted1, key1)
	if err != nil {
		t.Fatalf("Decryption with old key failed: %v", err)
	}

	encrypted2, err := encryptor.EncryptAES(decrypted, key2)
	if err != nil {
		t.Fatalf("Re-encryption with new key failed: %v", err)
	}

	// Verify new encryption works
	finalDecrypted, err := encryptor.DecryptAES(encrypted2, key2)
	if err != nil {
		t.Fatalf("Decryption with new key failed: %v", err)
	}

	if string(finalDecrypted) != plaintext {
		t.Error("Key rotation should preserve data integrity")
	}

	// Verify old key no longer works on new encryption
	_, err = encryptor.DecryptAES(encrypted2, key1)
	if err == nil {
		t.Error("Old key should not work on new encryption")
	}
}

// TestSecurityValidation tests security validation functions
func TestSecurityValidation(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	testCases := []struct {
		name          string
		key           []byte
		expectedValid bool
	}{
		{
			name:          "Valid AES-256 key",
			key:           make([]byte, 32),
			expectedValid: true,
		},
		{
			name:          "Invalid key - too short",
			key:           make([]byte, 8),
			expectedValid: false,
		},
		{
			name:          "Invalid key - too long",
			key:           make([]byte, 64),
			expectedValid: false,
		},
		{
			name:          "Nil key",
			key:           nil,
			expectedValid: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			isValid := encryptor.ValidateKey(tc.key)

			if isValid != tc.expectedValid {
				t.Errorf("Expected key validation %v, got %v", tc.expectedValid, isValid)
			}
		})
	}
}

// TestPDPACompliantEncryption tests PDPA-compliant encryption
func TestPDPACompliantEncryption(t *testing.T) {
	encryptor := encryptionutils.NewEncryptionUtils()

	personalData := encryptionutils.PersonalData{
		UserID:    "USER-12345",
		NRIC:      "S1234567A",
		Name:      "John Doe",
		Phone:     "+65 9123 4567",
		Email:     "john.doe@example.com",
		Address:   "123 Orchard Road, Singapore 238864",
		DataType:  encryptionutils.SensitivePersonalData,
		Consent:   true,
		Purpose:   "Financial planning calculations",
		Retention: 365 * 7, // 7 years
	}

	// Encrypt personal data with PDPA compliance
	encrypted, metadata, err := encryptor.EncryptPersonalDataPDPA(personalData)
	if err != nil {
		t.Fatalf("PDPA encryption failed: %v", err)
	}

	// Verify metadata includes compliance information
	if metadata.EncryptionStandard != "AES-256-GCM" {
		t.Errorf("Expected AES-256-GCM, got %s", metadata.EncryptionStandard)
	}

	if !metadata.PDPACompliant {
		t.Error("Encryption should be PDPA compliant")
	}

	// Decrypt and verify
	decrypted, err := encryptor.DecryptPersonalDataPDPA(encrypted, metadata)
	if err != nil {
		t.Fatalf("PDPA decryption failed: %v", err)
	}

	if decrypted.NRIC != personalData.NRIC {
		t.Error("Decrypted NRIC does not match original")
	}
	if decrypted.Name != personalData.Name {
		t.Error("Decrypted name does not match original")
	}
}

// Benchmark tests for performance requirements
func BenchmarkAESEncryption(b *testing.B) {
	encryptor := encryptionutils.NewEncryptionUtils()
	key := make([]byte, 32)
	rand.Read(key)
	plaintext := []byte("Financial data to encrypt for benchmarking purposes")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := encryptor.EncryptAES(plaintext, key)
		if err != nil {
			b.Fatalf("Encryption failed: %v", err)
		}
	}
}

func BenchmarkAESDecryption(b *testing.B) {
	encryptor := encryptionutils.NewEncryptionUtils()
	key := make([]byte, 32)
	rand.Read(key)
	plaintext := []byte("Financial data to encrypt for benchmarking purposes")

	encrypted, err := encryptor.EncryptAES(plaintext, key)
	if err != nil {
		b.Fatalf("Setup encryption failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := encryptor.DecryptAES(encrypted, key)
		if err != nil {
			b.Fatalf("Decryption failed: %v", err)
		}
	}
}

func BenchmarkPasswordHashing(b *testing.B) {
	encryptor := encryptionutils.NewEncryptionUtils()
	password := "BenchmarkPassword123!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := encryptor.HashPassword(password, 10) // Lower cost for benchmark
		if err != nil {
			b.Fatalf("Password hashing failed: %v", err)
		}
	}
}

func BenchmarkKeyGeneration(b *testing.B) {
	encryptor := encryptionutils.NewEncryptionUtils()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := encryptor.GenerateKey(32)
		if err != nil {
			b.Fatalf("Key generation failed: %v", err)
		}
	}
}