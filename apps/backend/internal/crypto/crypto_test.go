package crypto

import (
	"bytes"
	"testing"
)

func newTestCipher(t *testing.T, seed byte) *Cipher {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = seed + byte(i)
	}
	c, err := New(key)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestEncryptDecryptRoundtrip(t *testing.T) {
	c := newTestCipher(t, 1)
	plain := []byte("jawaban-rahasia-peserta")

	blob, err := c.Encrypt(plain)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if bytes.Contains(blob, plain) {
		t.Fatal("ciphertext mengandung plaintext")
	}
	if blob[0] != keyVersion {
		t.Fatalf("prefix versi salah: %d", blob[0])
	}

	got, err := c.Decrypt(blob)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("roundtrip beda: %q", got)
	}
}

func TestEncryptNilStaysNil(t *testing.T) {
	c := newTestCipher(t, 2)
	blob, err := c.Encrypt(nil)
	if err != nil || blob != nil {
		t.Fatalf("Encrypt(nil) = %v, %v; want nil, nil", blob, err)
	}
	got, err := c.Decrypt(nil)
	if err != nil || got != nil {
		t.Fatalf("Decrypt(nil) = %v, %v; want nil, nil", got, err)
	}
}

func TestEncryptUniqueNonce(t *testing.T) {
	c := newTestCipher(t, 3)
	a, _ := c.Encrypt([]byte("sama"))
	b, _ := c.Encrypt([]byte("sama"))
	if bytes.Equal(a, b) {
		t.Fatal("dua enkripsi teks sama menghasilkan ciphertext identik (nonce dipakai ulang)")
	}
}

func TestWrongKeyFails(t *testing.T) {
	good := newTestCipher(t, 4)
	bad := newTestCipher(t, 100) // kunci berbeda

	blob, err := good.Encrypt([]byte("rahasia"))
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if _, err := bad.Decrypt(blob); err == nil {
		t.Fatal("decrypt dengan kunci salah harus gagal")
	}
}

func TestTamperedCiphertextFails(t *testing.T) {
	c := newTestCipher(t, 5)
	blob, _ := c.Encrypt([]byte("rahasia"))
	blob[len(blob)-1] ^= 0xFF // ubah byte terakhir (tag)
	if _, err := c.Decrypt(blob); err == nil {
		t.Fatal("ciphertext yang diubah harus gagal decrypt")
	}
}

func TestRejectsBadInput(t *testing.T) {
	c := newTestCipher(t, 6)
	if _, err := c.Decrypt([]byte("pendek")); err == nil {
		t.Fatal("ciphertext pendek harus ditolak")
	}
	badVersion := make([]byte, 40)
	badVersion[0] = 99
	if _, err := c.Decrypt(badVersion); err == nil {
		t.Fatal("versi kunci tidak dikenal harus ditolak")
	}
	if _, err := New(make([]byte, 16)); err == nil {
		t.Fatal("kunci bukan 32 byte harus ditolak")
	}
}

func TestStringVariants(t *testing.T) {
	c := newTestCipher(t, 7)
	s := "kunci-esai"
	blob, err := c.EncryptString(&s)
	if err != nil {
		t.Fatalf("EncryptString: %v", err)
	}
	got, err := c.DecryptString(blob)
	if err != nil {
		t.Fatalf("DecryptString: %v", err)
	}
	if got == nil || *got != s {
		t.Fatalf("roundtrip string beda: %v", got)
	}

	nilBlob, _ := c.EncryptString(nil)
	if nilBlob != nil {
		t.Fatal("EncryptString(nil) harus nil")
	}
}
