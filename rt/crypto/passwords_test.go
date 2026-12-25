package crypto

import (
	"encoding/hex"
	"testing"
)

// The first case is from RFC 7914, the others were made with Python's hashlib.
func TestStretch(t *testing.T) {
	for _, c := range []struct {
		password, salt string
		rounds         int
		want           string
	}{
		{"passwd", "salt", 1, "55ac046e56e3089fec1691c22544b605f94185216dde0465e68b9d57c20dacbc"},
		{"password", "salt", 4096, "c5e478d59288c841aa530db6845c4c8d962893a001ce4e11a4963873aa98134a"},
		{"şifre", "tuz", 1000, "a005a004b19b907726c230778904447c324d233bb83fdd50ee133a5443c2b494"},
	} {
		if got := hex.EncodeToString(stretch(c.password, c.salt, c.rounds)); got != c.want {
			t.Errorf("%s: %s", c.password, got)
		}
	}
}
