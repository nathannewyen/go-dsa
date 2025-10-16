package hashmap

import "hash/fnv"

const defaultBucketCount = 16

// entry represents a key-value pair stored in the hash map.
type entry[V any] struct {
	key   string
	value V
}

// HashMap implements a hash map with separate chaining for collision resolution.
// Each bucket is a slice of entries that share the same hash index.
type HashMap[V any] struct {
	buckets     [][]entry[V]
	bucketCount int
	size        int
}

// New creates a hash map with the default number of buckets.
func New[V any]() *HashMap[V] {
	return &HashMap[V]{
		buckets:     make([][]entry[V], defaultBucketCount),
		bucketCount: defaultBucketCount,
		size:        0,
	}
}

// hashKey computes the bucket index for a given key using FNV-1a hashing.
func (hm *HashMap[V]) hashKey(key string) int {
	hasher := fnv.New32a()
	hasher.Write([]byte(key))
	hashedValue := hasher.Sum32()
	return int(hashedValue) % hm.bucketCount
}

// Put inserts or updates a key-value pair in the hash map.
// If the key already exists, its value is replaced.
func (hm *HashMap[V]) Put(key string, value V) {
	bucketIndex := hm.hashKey(key)

	// Check if the key already exists in this bucket
	for entryIndex, existingEntry := range hm.buckets[bucketIndex] {
		if existingEntry.key == key {
			hm.buckets[bucketIndex][entryIndex].value = value
			return
		}
	}

	// Key does not exist yet, append a new entry to the bucket
	hm.buckets[bucketIndex] = append(hm.buckets[bucketIndex], entry[V]{key: key, value: value})
	hm.size++
}

// Get retrieves the value associated with the given key.
// Returns the value and true if found, zero value and false otherwise.
func (hm *HashMap[V]) Get(key string) (V, bool) {
	bucketIndex := hm.hashKey(key)

	for _, existingEntry := range hm.buckets[bucketIndex] {
		if existingEntry.key == key {
			return existingEntry.value, true
		}
	}

	var zeroValue V
	return zeroValue, false
}

// Delete removes a key-value pair from the hash map.
// Returns true if the key was found and removed, false otherwise.
func (hm *HashMap[V]) Delete(key string) bool {
	bucketIndex := hm.hashKey(key)

	for entryIndex, existingEntry := range hm.buckets[bucketIndex] {
		if existingEntry.key == key {
			// Remove entry by swapping with the last element and truncating
			lastIndex := len(hm.buckets[bucketIndex]) - 1
			hm.buckets[bucketIndex][entryIndex] = hm.buckets[bucketIndex][lastIndex]
			hm.buckets[bucketIndex] = hm.buckets[bucketIndex][:lastIndex]
			hm.size--
			return true
		}
	}

	return false
}

// Contains checks if a key exists in the hash map.
func (hm *HashMap[V]) Contains(key string) bool {
	_, found := hm.Get(key)
	return found
}

// Size returns the number of key-value pairs in the hash map.
func (hm *HashMap[V]) Size() int {
	return hm.size
}

// Keys returns all keys currently stored in the hash map.
func (hm *HashMap[V]) Keys() []string {
	allKeys := make([]string, 0, hm.size)

	for _, bucket := range hm.buckets {
		for _, existingEntry := range bucket {
			allKeys = append(allKeys, existingEntry.key)
		}
	}

	return allKeys
}
