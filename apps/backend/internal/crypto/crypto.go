// Package crypto menyediakan enkripsi kolom di level aplikasi (envelope
// sederhana AES-256-GCM) untuk data yang sensitif saat-at-rest, misalnya
// jawaban peserta dan kunci jawaban.
//
// Format ciphertext: versi-kunci(1 byte) || nonce(12) || ciphertext+tag(16).
// Prefix versi memungkinkan rotasi kunci di masa depan tanpa mengubah
// format kolom.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
)

// keyVersion adalah versi kunci saat ini; ikut disimpan di ciphertext.
const keyVersion byte = 1

// Cipher mengenkripsi/mendekripsi kolom sebelum masuk/keluar database.
type Cipher struct {
	aead cipher.AEAD
}

// New membangun Cipher dari kunci 32 byte (AES-256).
func New(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("kunci enkripsi harus 32 byte, dapat %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Encrypt menghasilkan versi || nonce || ciphertext+tag.
// Input nil menghasilkan nil (kolom tetap NULL).
func (c *Cipher) Encrypt(plain []byte) ([]byte, error) {
	if plain == nil {
		return nil, nil
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("buat nonce: %w", err)
	}
	out := make([]byte, 0, 1+len(nonce)+len(plain)+c.aead.Overhead())
	out = append(out, keyVersion)
	out = append(out, nonce...)
	return c.aead.Seal(out, nonce, plain, nil), nil
}

// Decrypt membalik Encrypt. Input nil menghasilkan nil.
func (c *Cipher) Decrypt(blob []byte) ([]byte, error) {
	if blob == nil {
		return nil, nil
	}
	// versi(1) + nonce(12) + tag(16) = panjang minimum.
	if len(blob) < 29 {
		return nil, errors.New("ciphertext terlalu pendek")
	}
	if blob[0] != keyVersion {
		return nil, fmt.Errorf("versi kunci tidak dikenal: %d", blob[0])
	}
	nonce := blob[1 : 1+c.aead.NonceSize()]
	plain, err := c.aead.Open(nil, nonce, blob[1+c.aead.NonceSize():], nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}
	return plain, nil
}

// EncryptString varian *string; nil tetap nil.
func (c *Cipher) EncryptString(s *string) ([]byte, error) {
	if s == nil {
		return nil, nil
	}
	return c.Encrypt([]byte(*s))
}

// DecryptString varian *string; nil tetap nil.
func (c *Cipher) DecryptString(blob []byte) (*string, error) {
	plain, err := c.Decrypt(blob)
	if err != nil {
		return nil, err
	}
	if plain == nil {
		return nil, nil
	}
	s := string(plain)
	return &s, nil
}
