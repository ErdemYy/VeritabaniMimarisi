package engine

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	// ErrKeyNotFound is returned when a requested key does not exist in the KeyDir.
	ErrKeyNotFound = errors.New("key not found")
	// ErrChecksumFailed is returned if the data read from disk is corrupted.
	ErrChecksumFailed = errors.New("checksum failed")
)

// DB represents a single local Bitcask-like storage engine instance.
type DB struct {
	file   *os.File
	keyDir *KeyDir
	mu     sync.Mutex // Ensures thread-safe disk writes and seeks
	offset int64      // Tracks the current write offset in the active file
}

// Open creates or opens the active data file in the given directory path.
// It reconstructs the memory index (KeyDir) upon booting if a file exists.
func Open(directoryPath string) (*DB, error) {
	if err := os.MkdirAll(directoryPath, 0755); err != nil {
		return nil, err
	}

	// For Phase 1 & 2, we use a single active file named "active.data"
	filePath := filepath.Join(directoryPath, "active.data")

	// Open in O_APPEND to always write at the end. O_CREATE creates if missing. O_RDWR for reads/writes.
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}

	db := &DB{
		file:   file,
		keyDir: NewKeyDir(),
		offset: 0,
	}

	// Build the memory index from disk if the file has data
	if err := db.loadIndexFromDisk(); err != nil {
		file.Close()
		return nil, err
	}

	return db, nil
}

// loadIndexFromDisk sequentially reads the entire file and rebuilds the KeyDir index.
func (db *DB) loadIndexFromDisk() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// 1. Seek to the beginning of the active file
	if _, err := db.file.Seek(0, os.SEEK_SET); err != nil {
		return err
	}

	var currentOffset int64 = 0

	// 2. Loop to read records
	for {
		headerBuf := make([]byte, HeaderSize)
		n, err := db.file.Read(headerBuf)
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		if n < HeaderSize {
			return errors.New("corrupted file: incomplete header")
		}

		header := DecodeHeader(headerBuf)
		if header == nil {
			return errors.New("failed to decode header")
		}

		// Read the exact Key bytes
		keyBuf := make([]byte, header.KeySize)
		if _, err := db.file.Read(keyBuf); err != nil {
			return err
		}

		// Read the exact Value bytes
		valueBuf := make([]byte, header.ValueSize)
		if _, err := db.file.Read(valueBuf); err != nil {
			return err
		}

		// Verify the CRC32 checksum
		if CalculateCRC(keyBuf, valueBuf) != header.CRC {
			return ErrChecksumFailed
		}

		// Update KeyDir based on whether it is a valid record or a Tombstone
		if header.ValueSize > 0 {
			meta := Meta{
				FileID:    0,
				ValuePos:  currentOffset, // Exact byte offset where the record starts
				ValueSize: header.ValueSize,
				Timestamp: header.Timestamp,
			}
			db.keyDir.Put(string(keyBuf), meta)
		} else {
			// ValueSize == 0 signifies a Tombstone
			db.keyDir.Delete(string(keyBuf))
		}

		// Track current offset
		currentOffset += int64(HeaderSize + header.KeySize + header.ValueSize)
	}

	db.offset = currentOffset

	// Ensure the file pointer is at the very end for subsequent writes
	if _, err := db.file.Seek(0, os.SEEK_END); err != nil {
		return err
	}

	return nil
}

// Put serializes the record, appends it to the active file, and updates the KeyDir with the new offset.
func (db *DB) Put(key, value []byte) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	record := &Record{
		Timestamp: uint32(time.Now().Unix()),
		Key:       key,
		Value:     value,
	}

	buf := record.Encode()

	// Append to the active file
	n, err := db.file.Write(buf)
	if err != nil {
		return err
	}

	// Update the memory index (KeyDir)
	meta := Meta{
		FileID:    0,
		ValuePos:  db.offset, // Exact byte offset where the record starts
		ValueSize: uint32(len(value)),
		Timestamp: record.Timestamp,
	}
	db.keyDir.Put(string(key), meta)

	// Update the current write offset
	db.offset += int64(n)

	return nil
}

// Get looks up the key in KeyDir, seeks to the record in the file, verifies CRC, and returns the value.
func (db *DB) Get(key []byte) ([]byte, error) {
	meta, exists := db.keyDir.Get(string(key))
	if !exists {
		return nil, ErrKeyNotFound
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	// 1. Seek to the start of the record
	if _, err := db.file.Seek(meta.ValuePos, os.SEEK_SET); err != nil {
		return nil, err
	}

	// 2. Read the header to get sizes and the CRC
	headerBuf := make([]byte, HeaderSize)
	if _, err := db.file.Read(headerBuf); err != nil {
		return nil, err
	}

	header := DecodeHeader(headerBuf)
	if header == nil {
		return nil, errors.New("failed to decode header")
	}

	// 3. Read the exact Key bytes
	keyBuf := make([]byte, header.KeySize)
	if _, err := db.file.Read(keyBuf); err != nil {
		return nil, err
	}

	// 4. Read the exact ValueSize bytes
	valueBuf := make([]byte, header.ValueSize)
	if _, err := db.file.Read(valueBuf); err != nil {
		return nil, err
	}

	// 5. Verify the CRC
	if CalculateCRC(keyBuf, valueBuf) != header.CRC {
		return nil, ErrChecksumFailed
	}

	return valueBuf, nil
}

// Delete appends a new record with an empty value (Tombstone) and removes the key from KeyDir.
func (db *DB) Delete(key []byte) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Check if the key exists before deleting
	_, exists := db.keyDir.Get(string(key))
	if !exists {
		return ErrKeyNotFound
	}

	record := &Record{
		Timestamp: uint32(time.Now().Unix()),
		Key:       key,
		Value:     nil, // Empty value acts as a Tombstone
	}

	buf := record.Encode()

	// Append the Tombstone record
	n, err := db.file.Write(buf)
	if err != nil {
		return err
	}

	// Remove from the memory index
	db.keyDir.Delete(string(key))

	db.offset += int64(n)

	return nil
}

// Close releases the resources held by the DB (closes the file).
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.file.Close()
}

// KeyCount returns the total number of keys currently active in the database index.
func (db *DB) KeyCount() int {
	return db.keyDir.Count()
}

// Scan retrieves all key-value pairs matching a given prefix.
func (db *DB) Scan(prefix string) (map[string][]byte, error) {
	keys := db.keyDir.Scan(prefix)
	results := make(map[string][]byte)
	
	for _, k := range keys {
		val, err := db.Get([]byte(k))
		if err == nil {
			results[k] = val
		}
	}
	
	return results, nil
}
