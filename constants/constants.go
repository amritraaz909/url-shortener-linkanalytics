package constants

const (
	DefaultServerPort  = "8080"
	DefaultServerAddr  = ":" + DefaultServerPort
	ShutdownTimeout    = 5 // seconds

	// CustomAliasMinLen/MaxLen bound user-supplied aliases; kept short enough to
	// stay URL-friendly but long enough to avoid trivial guessing collisions.
	CustomAliasMinLen = 3
	CustomAliasMaxLen = 32

	// CustomAliasPattern restricts aliases to URL-safe, unambiguous characters.
	CustomAliasPattern = `^[a-zA-Z0-9_-]+$`

	// Base62Alphabet is used to encode the short_code_seq sequence value into a
	// URL-safe code. 0-9A-Za-z, no padding or special characters.
	Base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)
