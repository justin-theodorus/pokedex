package pokecache

import (
    "testing"
    "time"
)

func TestAddGet(t *testing.T) {
    cache := NewCache(5 * time.Second)
    cache.Add("https://example.com", []byte("some data"))

    val, ok := cache.Get("https://example.com")
    if !ok {
        t.Errorf("expected to find key in cache")
    }
    if string(val) != "some data" {
        t.Errorf("expected 'some data', got '%s'", string(val))
    }
}

func TestReap(t *testing.T) {
    interval := 5 * time.Millisecond
    cache := NewCache(interval)
    cache.Add("https://example.com", []byte("some data"))

    time.Sleep(interval * 2) // wait for reaper to run

    _, ok := cache.Get("https://example.com")
    if ok {
        t.Errorf("expected entry to be reaped")
    }
}