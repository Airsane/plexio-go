package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryCacheExpires(t *testing.T) {
	c := NewMemory(time.Millisecond)
	if err := c.Set(context.Background(), "k", "v"); err != nil {
		t.Fatal(err)
	}
	v, ok, _ := c.Get(context.Background(), "k")
	if !ok || v != "v" {
		t.Fatal(v, ok)
	}
	time.Sleep(3 * time.Millisecond)
	_, ok, _ = c.Get(context.Background(), "k")
	if ok {
		t.Fatal("expired value returned")
	}
}
