package cache

import (
	"testing"
	"time"
)

func TestMemoryCacheReturnsStoredValueBeforeExpiry(t *testing.T) {
	c := NewMemory[string](time.Minute)

	c.Set("item", "value")

	got, ok := c.Get("item")
	if !ok {
		t.Fatal("expected cache hit")
	}
	if got != "value" {
		t.Fatalf("Get() = %q, want value", got)
	}
}

func TestMemoryCacheExpiresValues(t *testing.T) {
	c := NewMemory[string](10 * time.Millisecond)

	c.Set("item", "value")
	time.Sleep(20 * time.Millisecond)

	if got, ok := c.Get("item"); ok {
		t.Fatalf("expected cache miss after expiry, got %q", got)
	}
}

func TestMemoryCacheOverwriteRefreshesValue(t *testing.T) {
	c := NewMemory[string](time.Minute)

	c.Set("item", "old")
	c.Set("item", "new")

	got, ok := c.Get("item")
	if !ok {
		t.Fatal("expected cache hit")
	}
	if got != "new" {
		t.Fatalf("Get() = %q, want new", got)
	}
}
