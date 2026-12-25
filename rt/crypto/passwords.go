package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"strconv"
	"strings"

	"geer/rt"
)

// rounds makes guessing slow. It follows OWASP's advice for PBKDF2 with SHA-256.
const (
	rounds     = 600_000
	most       = 10_000_000
	salt_size  = 16
	nonce_size = 12
	magic      = "geer1"
)

// stretch is PBKDF2-HMAC-SHA256 with a 32 byte result, so a single block is enough.
func stretch(password, salt string, rounds int) []byte {
	h := hmac.New(sha256.New, []byte(password))
	h.Write([]byte(salt))
	var block [4]byte
	binary.BigEndian.PutUint32(block[:], 1)
	h.Write(block[:])
	u := h.Sum(nil)
	out := append([]byte{}, u...)
	for i := 1; i < rounds; i++ {
		h.Reset()
		h.Write(u)
		u = h.Sum(u[:0])
		for j := range out {
			out[j] ^= u[j]
		}
	}
	return out
}

// slow_stretch lets other tasks go on during the long calculation.
func slow_stretch(password, salt string, rounds int) (key []byte) {
	rt.Wait(func() { key = stretch(password, salt, rounds) })
	return key
}

// HashPassword gives a text that is safe to store. The same password looks different every time.
func HashPassword(password string) string {
	salt := string(RandomBytes(salt_size))
	b64 := base64.RawStdEncoding
	return "pbkdf2-sha256$" + strconv.Itoa(rounds) + "$" + b64.EncodeToString([]byte(salt)) + "$" + b64.EncodeToString(slow_stretch(password, salt, rounds))
}

func CheckPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		rt.Fail("bad-hash")
	}
	n, err := strconv.Atoi(parts[1])
	salt, salt_err := base64.RawStdEncoding.DecodeString(parts[2])
	want, want_err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || salt_err != nil || want_err != nil || n < 1 || n > most || len(want) != 32 {
		rt.Fail("bad-hash")
	}
	return subtle.ConstantTimeCompare(slow_stretch(password, string(salt), n), want) == 1
}

func locker(password, salt string) cipher.AEAD {
	block, err := aes.NewCipher(slow_stretch(password, salt, rounds))
	if err != nil {
		panic(err)
	}
	lock, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	return lock
}

// Encrypt uses AES-256-GCM: nobody can read the data or change it unnoticed.
// Layout: "geer1", 16 bytes salt, 12 bytes nonce, the encrypted data with its 16 byte seal.
func Encrypt(data, password string) rt.Bytes {
	salt, nonce := string(RandomBytes(salt_size)), string(RandomBytes(nonce_size))
	sealed := locker(password, salt).Seal(nil, []byte(nonce), []byte(data), []byte(magic))
	return rt.Bytes(magic + salt + nonce + string(sealed))
}

func Decrypt(data rt.Bytes, password string) rt.Bytes {
	head := len(magic) + salt_size + nonce_size
	if len(data) < head || string(data[:len(magic)]) != magic {
		rt.Fail("not-encrypted")
	}
	salt, nonce := string(data[len(magic):len(magic)+salt_size]), string(data[len(magic)+salt_size:head])
	open, err := locker(password, salt).Open(nil, []byte(nonce), []byte(data[head:]), []byte(magic))
	if err != nil {
		rt.Fail("bad-password")
	}
	return rt.Bytes(open)
}
