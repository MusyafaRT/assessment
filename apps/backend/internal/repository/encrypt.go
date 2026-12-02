package repository

import (
	"assessment/backend/internal/crypto"
)

// encryptStr mengubah *string plaintext menjadi []byte ciphertext;
// nil tetap nil (kolom NULL).
func encryptStr(c *crypto.Cipher, s *string) ([]byte, error) {
	return c.EncryptString(s)
}

// decryptStr mengubah ciphertext kolom menjadi *string plaintext.
func decryptStr(c *crypto.Cipher, blob []byte) (*string, error) {
	return c.DecryptString(blob)
}
