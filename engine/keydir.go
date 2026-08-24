package engine

import "sync"

// Meta stores the metadata for a single key, including its exact location on disk.
type Meta struct {
	FileID    int
	ValuePos  int64  // Exact byte offset in the file where the record starts
	ValueSize uint32 // Size of the value for quick retrieval
	Timestamp uint32 // Timestamp of the write
}

// KeyDir is an in-memory thread-safe map storing the locations of all active keys.
type KeyDir struct {
	index map[string]Meta
	mu    sync.RWMutex
}

// NewKeyDir initializes and returns a new empty KeyDir.
func NewKeyDir() *KeyDir {
	return &KeyDir{
		index: make(map[string]Meta),
	}
}

// Put adds or updates a key and its metadata in the index.
func (kd *KeyDir) Put(key string, meta Meta) {
	kd.mu.Lock()
	defer kd.mu.Unlock()
	kd.index[key] = meta
}

// Get retrieves the metadata for a given key.
// Returns a boolean indicating whether the key exists in the index.
func (kd *KeyDir) Get(key string) (Meta, bool) {
	kd.mu.RLock()
	defer kd.mu.RUnlock()
	meta, exists := kd.index[key]
	return meta, exists
}

// Delete removes a key's metadata from the index (used for tombstones).
func (kd *KeyDir) Delete(key string) {
	kd.mu.Lock()
	defer kd.mu.Unlock()
	delete(kd.index, key)
}

// Clear completely empties the memory index.
func (kd *KeyDir) Clear() {
	kd.mu.Lock()
	defer kd.mu.Unlock()
	kd.index = make(map[string]Meta)
}

// Count returns the current total number of keys stored in the memory index.
func (kd *KeyDir) Count() int {
	kd.mu.RLock()
	defer kd.mu.RUnlock()
	return len(kd.index)
}

// Scan returns all keys that match the given prefix.
func (kd *KeyDir) Scan(prefix string) []string {
	kd.mu.RLock()
	defer kd.mu.RUnlock()
	
	var keys []string
	for k := range kd.index {
		if prefix == "" || (len(k) >= len(prefix) && k[:len(prefix)] == prefix) {
			keys = append(keys, k)
		}
	}
	return keys
}
