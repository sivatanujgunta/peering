package job

import (
	"testing"
	"time"
)

func TestNewID_Format(t *testing.T) {
	id := NewID()
	if len(id) != 26 {
		t.Errorf("ID length = %d, want 26", len(id))
	}
	for _, c := range id {
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z')) {
			t.Errorf("ID contains invalid character: %c", c)
		}
	}
}

func TestNewID_Uniqueness(t *testing.T) {
	seen := make(map[string]bool, 1000)
	for range 1000 {
		id := NewID()
		if seen[id] {
			t.Fatalf("duplicate ID: %s", id)
		}
		seen[id] = true
	}
}

func TestNewID_Sortable(t *testing.T) {
	id1 := NewID()
	time.Sleep(2 * time.Millisecond)
	id2 := NewID()
	if id2 <= id1 {
		t.Errorf("IDs not time-sorted: %s should be > %s", id2, id1)
	}
}
