package storage

import "testing"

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
