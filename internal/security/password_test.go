package security_test

import (
	"strings"
	"testing"

	"pos-api/internal/security"
)

func TestHashPasswordVerifies(t *testing.T) {
	hash, err := security.HashPassword("rahasia-sekali")
	if err != nil {
		t.Fatalf("hash gagal: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("format hash tidak argon2id: %q", hash)
	}
	if strings.Contains(hash, "rahasia-sekali") {
		t.Fatal("hash tidak boleh memuat password asli")
	}

	valid, err := security.VerifyPassword("rahasia-sekali", hash)
	if err != nil {
		t.Fatalf("verifikasi gagal: %v", err)
	}
	if !valid {
		t.Fatal("password yang benar harus lolos")
	}

	valid, err = security.VerifyPassword("salah", hash)
	if err != nil {
		t.Fatalf("verifikasi password salah tidak boleh error: %v", err)
	}
	if valid {
		t.Fatal("password yang salah harus ditolak")
	}
}

func TestHashPasswordUsesFreshSalt(t *testing.T) {
	first, err := security.HashPassword("sama")
	if err != nil {
		t.Fatalf("hash pertama gagal: %v", err)
	}
	second, err := security.HashPassword("sama")
	if err != nil {
		t.Fatalf("hash kedua gagal: %v", err)
	}
	if first == second {
		t.Fatal("dua hash password yang sama tidak boleh identik")
	}
}

func TestVerifyPasswordRejectsBrokenHash(t *testing.T) {
	cases := []string{
		"",
		"$argon2id$",
		"$argon2id$v=19$m=65536,t=3,p=2$hanya-salt",
		"$bcrypt$v=19$m=65536,t=3,p=2$c2FsdA$a2V5",
	}

	for _, encoded := range cases {
		if _, err := security.VerifyPassword("apa saja", encoded); err == nil {
			t.Fatalf("hash rusak %q harus menghasilkan error", encoded)
		}
	}
}
