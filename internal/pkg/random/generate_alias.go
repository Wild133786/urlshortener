package random

import (
	"math/rand/v2"
	"strings"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func CreateAlias(lenght int) string {
	var sb strings.Builder
	sb.Grow(lenght)
	for i := 0; i < lenght; i++ {
		idx := rand.IntN(len(alphabet))
		sb.WriteByte(alphabet[idx])
	}
	return sb.String()
}
