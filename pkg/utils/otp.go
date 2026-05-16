package utils

import (
	"crypto/rand"
	"io"
)

func GenerateRandomOTP(max int) string {
	var table = []byte("0123456789")
	b := make([]byte, max)

	if _, err := io.ReadAtLeast(rand.Reader, b, max); err != nil {
		panic(err)
	}
	for i := 0; i < len(b); i++ {
		b[i] = table[int(b[i])%len(table)]
	}

	return string(b)
}
