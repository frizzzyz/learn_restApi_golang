package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterBlocksAfterLimit(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter := NewRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("127.0.0.1") {
		t.Fatal("permintaan pertama harus lolos")
	}
	if !limiter.Allow("127.0.0.1") {
		t.Fatal("permintaan kedua harus lolos")
	}
	if limiter.Allow("127.0.0.1") {
		t.Fatal("permintaan ketiga harus ditolak")
	}
	if !limiter.Allow("127.0.0.2") {
		t.Fatal("IP lain tidak boleh terkena limit IP pertama")
	}
}

func TestRateLimiterResetsAfterWindow(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter := NewRateLimiter(1, time.Minute)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("127.0.0.1") {
		t.Fatal("permintaan pertama harus lolos")
	}
	if limiter.Allow("127.0.0.1") {
		t.Fatal("permintaan kedua harus ditolak")
	}

	now = now.Add(time.Minute)
	if !limiter.Allow("127.0.0.1") {
		t.Fatal("setelah jendela habis, permintaan harus lolos lagi")
	}
}
