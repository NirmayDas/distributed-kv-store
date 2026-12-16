package storage

import (
	"strconv"
	"sync"
	"testing"
	"sync/atomic"
)

func TestPutAndGet(t *testing.T) {
	engine := NewMemoryEngine()

	if err := engine.Put("name", "Alex"); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	value, err := engine.Get("name")

	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if value != "Alex" {
		t.Errorf("Expected Alex, got %q", value)
	}
}

func TestOverwrite(t *testing.T) {
	engine := NewMemoryEngine()

	if err := engine.Put("name", "Alex"); err != nil {
		t.Fatal(err)
	}

	if err := engine.Put("name", "John"); err != nil {
		t.Fatal(err)
	}

	value, err := engine.Get("name")

	if err != nil {
		t.Fatal(err)
	}

	if value != "John" {
		t.Errorf("Expected John, got %q", value)
	}
}

func TestGetMissingKey(t *testing.T) {
	engine := NewMemoryEngine()

	_, err := engine.Get("missing")

	if err == nil {
		t.Error("Expected an error for missing key")
	}
}

func TestEmptyValue(t *testing.T) {
	engine := NewMemoryEngine()

	if err := engine.Put("empty", ""); err != nil {
		t.Fatal(err)
	}

	value, err := engine.Get("empty")

	if err != nil {
		t.Fatalf("Empty value should not cause an error: %v", err)
	}

	if value != "" {
		t.Errorf("Expected empty string, got %q", value)
	}
}

func TestDelete(t *testing.T) {
	engine := NewMemoryEngine()

	if err := engine.Put("name", "Alex"); err != nil {
		t.Fatal(err)
	}

	if err := engine.Delete("name"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err := engine.Get("name")

	if err == nil {
		t.Error("Expected an error after deleting key")
	}

	exists, err := engine.Exists("name")

	if err != nil {
		t.Fatal(err)
	}

	if exists {
		t.Error("Deleted key should not exist")
	}
}

func TestDeleteMissingKey(t *testing.T) {
	engine := NewMemoryEngine()

	err := engine.Delete("missing")

	if err == nil {
		t.Error("Expected an error when deleting missing key")
	}
}

func TestExists(t *testing.T) {
	engine := NewMemoryEngine()

	if err := engine.Put("name", "Alex"); err != nil {
		t.Fatal(err)
	}

	exists, err := engine.Exists("name")

	if err != nil {
		t.Fatal(err)
	}

	if !exists {
		t.Error("Expected key to exist")
	}
}

func TestExistsMissingKey(t *testing.T) {
	engine := NewMemoryEngine()

	exists, err := engine.Exists("missing")

	if err != nil {
		t.Fatalf("Exists should not return an error: %v", err)
	}

	if exists {
		t.Error("Expected key not to exist")
	}
}

func TestIndependentInstances(t *testing.T) {
	engine1 := NewMemoryEngine()
	engine2 := NewMemoryEngine()

	if err := engine1.Put("name", "Alex"); err != nil {
		t.Fatal(err)
	}

	exists, err := engine2.Exists("name")

	if err != nil {
		t.Fatal(err)
	}

	if exists {
		t.Error("Separate engine instances should not share data")
	}
}

func TestConcurrentWrites(t *testing.T) {
    engine1 := NewMemoryEngine()
    var wg sync.WaitGroup

    for i := 0; i < 1000; i++ {
        wg.Add(1)

        go func(i int) {
            defer wg.Done()

            key := strconv.Itoa(i)

            if err := engine1.Put(key, key); err != nil {
                t.Errorf("Put failed for key %s: %v", key, err)
            }
        }(i)
    }

    wg.Wait()

    // Verify all 1,000 key-value pairs
    for i := 0; i < 1000; i++ {
        key := strconv.Itoa(i)
        value, err := engine1.Get(key)

        if err != nil {
            t.Errorf("Failed to retrieve key %s: %v", key, err)
        } else if value != key {
            t.Errorf("Expected %s, got %s", key, value)
        }
    }
}

func TestConcurrentReads(t *testing.T) {
    engine := NewMemoryEngine()
    var wg sync.WaitGroup

    if err := engine.Put("name", "Alex"); err != nil {
        t.Fatal(err)
    }

    for i := 0; i < 1000; i++ {
        wg.Add(1)

        go func() {
            defer wg.Done()

            value, err := engine.Get("name")

            if err != nil {
                t.Errorf("Get failed: %v", err)
            } else if value != "Alex" {
                t.Errorf("Expected Alex, got %q", value)
            }
        }()
    }

    wg.Wait()
}

func TestConcurrentReadWrite(t *testing.T) {
    engine := NewMemoryEngine()
    var wg sync.WaitGroup

    if err := engine.Put("counter", "0"); err != nil {
        t.Fatal(err)
    }

    for i := 0; i < 1000; i++ {
        wg.Add(2)

        // Writer goroutine
        go func(i int) {
            defer wg.Done()

            if err := engine.Put("counter", strconv.Itoa(i)); err != nil {
                t.Errorf("Put failed: %v", err)
            }
        }(i)

        // Reader goroutine
        go func() {
            defer wg.Done()

            value, err := engine.Get("counter")

            if err != nil {
                t.Errorf("Get failed: %v", err)
                return
            }

            n, err := strconv.Atoi(value)
            if err != nil || n < 0 || n >= 1000 {
                t.Errorf("Unexpected value: %q", value)
            }
        }()
    }

    wg.Wait()
}

func TestConcurrentDeletes(t *testing.T) {
    engine := NewMemoryEngine()
    var wg sync.WaitGroup
    var successes atomic.Int32

    if err := engine.Put("name", "Alex"); err != nil {
        t.Fatal(err)
    }

    for i := 0; i < 1000; i++ {
        wg.Add(1)

        go func() {
            defer wg.Done()

            if err := engine.Delete("name"); err == nil {
                successes.Add(1)
            }
        }()
    }

    wg.Wait()

    if successes.Load() != 1 {
        t.Errorf("Expected exactly 1 successful deletion, got %d",
            successes.Load())
    }

    exists, err := engine.Exists("name")

    if err != nil || exists {
        t.Error("Key should no longer exist")
    }
}