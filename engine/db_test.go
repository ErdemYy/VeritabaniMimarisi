package engine

import (
	"bytes"
	"os"
	"sync"
	"testing"
)

func TestDB_PutAndGet(t *testing.T) {
	// 1. Open a DB in a temp directory
	dir, err := os.MkdirTemp("", "bitcask_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir) // clean up

	db, err := Open(dir)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	key := []byte("hello")
	value := []byte("world")

	// 2. Put a key-value
	err = db.Put(key, value)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// 3. Get the key and verify data integrity
	got, err := db.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !bytes.Equal(got, value) {
		t.Fatalf("expected value %s, got %s", value, got)
	}
}

func TestDB_Delete(t *testing.T) {
	dir, err := os.MkdirTemp("", "bitcask_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	db, err := Open(dir)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	key := []byte("todelete")
	value := []byte("data")

	// Put the key
	if err := db.Put(key, value); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// 4. Delete the key
	if err := db.Delete(key); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// 5. Ensure Get returns a "Not Found" error
	_, err = db.Get(key)
	if err != ErrKeyNotFound {
		t.Fatalf("expected ErrKeyNotFound, got %v", err)
	}
}

func TestDB_ConcurrentPuts(t *testing.T) {
	dir, err := os.MkdirTemp("", "bitcask_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	db, err := Open(dir)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	var wg sync.WaitGroup
	numRoutines := 50

	// 6. Verify thread safety by putting keys concurrently
	for i := 0; i < numRoutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := []byte{byte(id)}
			val := []byte("val")
			if err := db.Put(key, val); err != nil {
				t.Errorf("concurrent put failed: %v", err)
			}
		}(i)
	}

	// Wait for all routines to finish
	wg.Wait()

	// Verify all concurrent puts succeeded
	for i := 0; i < numRoutines; i++ {
		key := []byte{byte(i)}
		val, err := db.Get(key)
		if err != nil {
			t.Errorf("missing key %d: %v", i, err)
		}
		if !bytes.Equal(val, []byte("val")) {
			t.Errorf("expected val, got %s", string(val))
		}
	}
}

func TestDB_CrashRecovery(t *testing.T) {
	dir, err := os.MkdirTemp("", "bitcask_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	// Step 1: Open a DB in a temp directory, Put "key1":"val1" and "key2":"val2"
	db, err := Open(dir)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}

	if err := db.Put([]byte("key1"), []byte("val1")); err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if err := db.Put([]byte("key2"), []byte("val2")); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// Step 2: Delete "key1"
	if err := db.Delete([]byte("key1")); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Step 3: Close the DB (simulate crash/restart)
	if err := db.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Step 4: Open the DB again using the SAME temp directory
	dbReopened, err := Open(dir)
	if err != nil {
		t.Fatalf("failed to open db for recovery: %v", err)
	}
	defer dbReopened.Close()

	// Step 5: Assert that Get("key2") successfully returns "val2"
	val2, err := dbReopened.Get([]byte("key2"))
	if err != nil {
		t.Fatalf("expected key2 to be found, got error: %v", err)
	}
	if !bytes.Equal(val2, []byte("val2")) {
		t.Fatalf("expected val2, got %s", val2)
	}

	// Step 6: Assert that Get("key1") returns a Not Found error
	_, err = dbReopened.Get([]byte("key1"))
	if err != ErrKeyNotFound {
		t.Fatalf("expected ErrKeyNotFound for key1, got %v", err)
	}

	// Step 7: Put a new key "key3":"val3" and ensure it is successfully appended and readable
	if err := dbReopened.Put([]byte("key3"), []byte("val3")); err != nil {
		t.Fatalf("Put key3 failed: %v", err)
	}
	
	val3, err := dbReopened.Get([]byte("key3"))
	if err != nil {
		t.Fatalf("expected key3 to be found, got error: %v", err)
	}
	if !bytes.Equal(val3, []byte("val3")) {
		t.Fatalf("expected val3, got %s", val3)
	}
}
