package hashmap

import (
	"sort"
	"testing"
)

func TestNewHashMap(t *testing.T) {
	hashMap := New[int]()

	if hashMap.Size() != 0 {
		t.Errorf("expected size 0, got %d", hashMap.Size())
	}
}

func TestPutAndGet(t *testing.T) {
	hashMap := New[string]()

	hashMap.Put("name", "Nathan")
	hashMap.Put("city", "Portland")

	nameValue, found := hashMap.Get("name")
	if !found {
		t.Error("expected to find key 'name'")
	}
	if nameValue != "Nathan" {
		t.Errorf("expected 'Nathan', got %s", nameValue)
	}

	cityValue, found := hashMap.Get("city")
	if !found {
		t.Error("expected to find key 'city'")
	}
	if cityValue != "Portland" {
		t.Errorf("expected 'Portland', got %s", cityValue)
	}
}

func TestPutOverwrite(t *testing.T) {
	hashMap := New[int]()

	hashMap.Put("score", 100)
	hashMap.Put("score", 200)

	// Overwriting should not increase size
	if hashMap.Size() != 1 {
		t.Errorf("expected size 1 after overwrite, got %d", hashMap.Size())
	}

	scoreValue, found := hashMap.Get("score")
	if !found {
		t.Error("expected to find key 'score'")
	}
	if scoreValue != 200 {
		t.Errorf("expected 200 after overwrite, got %d", scoreValue)
	}
}

func TestGetMissingKey(t *testing.T) {
	hashMap := New[string]()

	_, found := hashMap.Get("nonexistent")
	if found {
		t.Error("expected get on missing key to return false")
	}
}

func TestDelete(t *testing.T) {
	hashMap := New[int]()

	hashMap.Put("a", 1)
	hashMap.Put("b", 2)
	hashMap.Put("c", 3)

	// Delete existing key
	removed := hashMap.Delete("b")
	if !removed {
		t.Error("expected delete to return true for existing key")
	}
	if hashMap.Size() != 2 {
		t.Errorf("expected size 2 after delete, got %d", hashMap.Size())
	}

	// Verify deleted key is gone
	_, found := hashMap.Get("b")
	if found {
		t.Error("expected deleted key to not be found")
	}

	// Delete non-existing key
	removed = hashMap.Delete("z")
	if removed {
		t.Error("expected delete to return false for non-existing key")
	}
}

func TestContains(t *testing.T) {
	hashMap := New[float64]()

	hashMap.Put("pi", 3.14159)

	if !hashMap.Contains("pi") {
		t.Error("expected contains to return true for existing key")
	}
	if hashMap.Contains("e") {
		t.Error("expected contains to return false for missing key")
	}
}

func TestKeys(t *testing.T) {
	hashMap := New[int]()

	hashMap.Put("x", 1)
	hashMap.Put("y", 2)
	hashMap.Put("z", 3)

	allKeys := hashMap.Keys()

	// Sort keys for deterministic comparison since hash map order is not guaranteed
	sort.Strings(allKeys)
	expectedKeys := []string{"x", "y", "z"}

	if len(allKeys) != len(expectedKeys) {
		t.Errorf("expected %d keys, got %d", len(expectedKeys), len(allKeys))
	}

	for keyIndex, expectedKey := range expectedKeys {
		if allKeys[keyIndex] != expectedKey {
			t.Errorf("expected key %s at index %d, got %s", expectedKey, keyIndex, allKeys[keyIndex])
		}
	}
}

func TestManyEntries(t *testing.T) {
	// Test with more entries than the default bucket count to exercise collision handling
	hashMap := New[int]()

	totalEntries := 100
	for entryNumber := 0; entryNumber < totalEntries; entryNumber++ {
		key := string(rune('A' + entryNumber%26))
		hashMap.Put(key, entryNumber)
	}

	// The last write for each key should be the stored value
	// 26 unique keys (A-Z), each overwritten multiple times
	if hashMap.Size() != 26 {
		t.Errorf("expected 26 unique keys, got %d", hashMap.Size())
	}
}
