package main

import "testing"

func TestAddSingle(t *testing.T) {
	m := NewStringIntMap()
	m.Add("age", 25)

	val, ok := m.Get("age")
	if !ok {
		t.Fatal("Key 'age' should exist")
	}
	if val != 25 {
		t.Errorf("Expected 25, got %d", val)
	}
}

func TestAddOverwrite(t *testing.T) {
	m := NewStringIntMap()
	m.Add("age", 25)
	m.Add("age", 30)

	val, _ := m.Get("age")
	if val != 30 {
		t.Errorf("Expected 30 after overwrite, got %d", val)
	}
}

func TestRemoveExisting(t *testing.T) {
	m := NewStringIntMap()
	m.Add("age", 25)
	m.Remove("age")

	if m.Exists("age") {
		t.Error("Key 'age' should not exist after removal")
	}
}

func TestRemoveNonExisting(t *testing.T) {
	m := NewStringIntMap()

	// Should not panic
	m.Remove("nonexistent")

	if len(m.data) != 0 {
		t.Error("Map should still be empty")
	}
}

func TestCopyBasic(t *testing.T) {
	m := NewStringIntMap()
	m.Add("a", 1)
	m.Add("b", 2)

	copied := m.Copy()

	if len(copied) != 2 {
		t.Errorf("Expected 2 elements, got %d", len(copied))
	}
	if copied["a"] != 1 || copied["b"] != 2 {
		t.Error("Copied values don't match")
	}
}

func TestCopyEmpty(t *testing.T) {
	m := NewStringIntMap()
	copied := m.Copy()

	if len(copied) != 0 {
		t.Errorf("Expected empty map, got %d elements", len(copied))
	}
}

func TestCopyIsDeepCopy(t *testing.T) {
	m := NewStringIntMap()
	m.Add("a", 1)

	copied := m.Copy()

	copied["a"] = 999
	copied["b"] = 2

	val, _ := m.Get("a")
	if val != 1 {
		t.Errorf("Original should still be 1, got %d", val)
	}
	if m.Exists("b") {
		t.Error("Original should not have key 'b'")
	}
}

func TestCopyOriginalChangeDoesNotAffectCopy(t *testing.T) {
	m := NewStringIntMap()
	m.Add("a", 1)

	copied := m.Copy()

	m.Add("a", 999)
	m.Add("b", 2)

	if copied["a"] != 1 {
		t.Errorf("Copy should still be 1, got %d", copied["a"])
	}
	if _, exists := copied["b"]; exists {
		t.Error("Copy should not have key 'b'")
	}
}

func TestExistsTrue(t *testing.T) {
	m := NewStringIntMap()
	m.Add("name", 42)

	if !m.Exists("name") {
		t.Error("Key 'name' should exist")
	}
}

func TestExistsFalse(t *testing.T) {
	m := NewStringIntMap()

	if m.Exists("nonexistent") {
		t.Error("Key should not exist")
	}
}

func TestExistsAfterRemove(t *testing.T) {
	m := NewStringIntMap()
	m.Add("name", 42)
	m.Remove("name")

	if m.Exists("name") {
		t.Error("Key should not exist after removal")
	}
}

func TestExistsZeroValue(t *testing.T) {
	m := NewStringIntMap()
	m.Add("zero", 0)

	if !m.Exists("zero") {
		t.Error("Key with zero value should still exist")
	}
}

func TestGetExisting(t *testing.T) {
	m := NewStringIntMap()
	m.Add("age", 25)

	val, ok := m.Get("age")
	if !ok {
		t.Fatal("Expected ok=true")
	}
	if val != 25 {
		t.Errorf("Expected 25, got %d", val)
	}
}

func TestGetNonExisting(t *testing.T) {
	m := NewStringIntMap()

	val, ok := m.Get("missing")
	if ok {
		t.Error("Expected ok=false for missing key")
	}
	if val != 0 {
		t.Errorf("Expected 0 for missing key, got %d", val)
	}
}

func TestGetAfterOverwrite(t *testing.T) {
	m := NewStringIntMap()
	m.Add("x", 10)
	m.Add("x", 20)

	val, ok := m.Get("x")
	if !ok {
		t.Fatal("Key should exist")
	}
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}
}

func TestGetAfterRemove(t *testing.T) {
	m := NewStringIntMap()
	m.Add("x", 10)
	m.Remove("x")

	_, ok := m.Get("x")
	if ok {
		t.Error("Expected ok=false after removal")
	}
}
