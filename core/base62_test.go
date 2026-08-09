package core

import (
	"regexp"
	"testing"
)

func TestEncodeBase62_KnownValues(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, "0"},
		{1, "1"},
		{61, "z"},
		{62, "10"},
		{3843, "zz"},
	}
	for _, tc := range cases {
		if got := encodeBase62(tc.n); got != tc.want {
			t.Errorf("encodeBase62(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

// TestEncodeBase62_NoCollisions is the actual "won't collide" guarantee: the
// encoding is a bijection over int64, so distinct counter values (which the
// DB sequence guarantees are never reused) always produce distinct codes.
func TestEncodeBase62_NoCollisions(t *testing.T) {
	const n = 200_000
	seen := make(map[string]int64, n)
	for i := int64(0); i < n; i++ {
		code := encodeBase62(i)
		if prev, ok := seen[code]; ok {
			t.Fatalf("collision: encodeBase62(%d) and encodeBase62(%d) both produced %q", prev, i, code)
		}
		seen[code] = i
	}
}

func TestEncodeBase62_URLSafe(t *testing.T) {
	safe := regexp.MustCompile(`^[0-9A-Za-z]+$`)
	for _, n := range []int64{0, 1, 61, 62, 3843, 1_000_000, 999_999_999} {
		if code := encodeBase62(n); !safe.MatchString(code) {
			t.Errorf("encodeBase62(%d) = %q contains non-alphanumeric characters", n, code)
		}
	}
}

// TestEncodeBase62_MonotonicLength checks length never shrinks as n grows,
// a basic sanity property of positional base-N encoding.
func TestEncodeBase62_MonotonicLength(t *testing.T) {
	prevLen := 0
	for n := int64(0); n < 100_000; n++ {
		l := len(encodeBase62(n))
		if l < prevLen {
			t.Fatalf("encodeBase62(%d) length %d shorter than previous length %d", n, l, prevLen)
		}
		prevLen = l
	}
}
