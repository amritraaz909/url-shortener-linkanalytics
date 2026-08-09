package core

import "github.com/amritraaz909/url-shortener-linkanalytics/constants"

// encodeBase62 deterministically maps a non-negative integer to a URL-safe
// string. It is a bijection over the alphabet: distinct inputs always
// produce distinct outputs, so collisions can only come from reusing an
// input value -- which short_code_seq (a Postgres SEQUENCE) never does.
func encodeBase62(n int64) string {
	alphabet := constants.Base62Alphabet
	base := int64(len(alphabet))

	if n == 0 {
		return string(alphabet[0])
	}

	var buf []byte
	for n > 0 {
		buf = append(buf, alphabet[n%base])
		n /= base
	}

	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}
