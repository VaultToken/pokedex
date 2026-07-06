package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestCacheAddAndGet(t *testing.T) {
	cache := NewCache(time.Minute)

	key := "https://pokeapi.co/api/v2/location-area"
	value := []byte("test data")

	cache.Add(key, value)

	got, ok := cache.Get(key)

	if !ok {
		t.Fatal("expected key to exist in cache")
	}

	if !bytes.Equal(got, value) {
		t.Fatalf("expected %q, got %q", value, got)
	}
}