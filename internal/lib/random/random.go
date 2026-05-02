package random

import (
	"math/rand"
	"time"
)

func NewRandomString(size int) string {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))

	chars := []rune("ABCDEFGHIJKLMNOPRSTUVWXYZ" + "abcdefghijklmnoprstuvwxyz" + "0123456789")

	arr := make([]rune, size)

	for i := range arr {
		arr[i] = chars[rnd.Intn(len(chars))]
	}

	return string(arr)
}
