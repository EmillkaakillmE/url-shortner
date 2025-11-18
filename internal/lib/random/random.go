package random

import (
	"math/rand"
	"time"
)

type CacheStorage interface {
	GetUsedAliases() ([]string, error)
}

func GetUniqueRandomString(size int, cacheStorage CacheStorage) string {

	usedRandomStrings, err := cacheStorage.GetUsedAliases()
	if err != nil {
		return ""
	}
	randAlias := NewRandomString(size)
	for contains(usedRandomStrings, randAlias) {
		randAlias = NewRandomString(size)
	}
	return randAlias
}

func contains(slice []string, needle string) bool {
	for _, candidate := range slice {
		if candidate == needle {
			return true
		}
	}
	return false
}

func NewRandomString(size int) string {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))

	chars := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	b := make([]rune, size)
	for i := range b {
		b[i] = chars[rnd.Intn(len(chars))]
	}

	return string(b)
}
