// Package crypto is Geer's crypto module.
package crypto

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"io"
	"os"

	"geer/rt"
)

func Sha256(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func Sha512(s string) string { h := sha512.Sum512([]byte(s)); return hex.EncodeToString(h[:]) }
func Sha1(s string) string   { h := sha1.Sum([]byte(s)); return hex.EncodeToString(h[:]) }
func Md5(s string) string    { h := md5.Sum([]byte(s)); return hex.EncodeToString(h[:]) }

func Hmac(key, s string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

func FileSha256(path string) string {
	f, err := os.Open(path)
	if err != nil {
		rt.FileSize(path)
		rt.Fail("file-denied", rt.ShowIn(path))
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		rt.Fail("file-other", rt.ShowIn(path), err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Token gives secure random characters, good for passwords and keys.
func Token(bytes int64) string {
	if bytes < 0 {
		rt.Fail("negative", bytes)
	}
	return hex.EncodeToString([]byte(RandomBytes(bytes)))
}

func RandomBytes(count int64) rt.Bytes {
	if count < 0 {
		rt.Fail("negative", count)
	}
	b := make([]byte, count)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return rt.Bytes(b)
}

func Base64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func FromBase64(s string) string {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		rt.Fail("bad-decode", "base64")
	}
	return string(b)
}

func Hex(s string) string { return hex.EncodeToString([]byte(s)) }

func FromHex(s string) string {
	b, err := hex.DecodeString(s)
	if err != nil {
		rt.Fail("bad-decode", "hex")
	}
	return string(b)
}
