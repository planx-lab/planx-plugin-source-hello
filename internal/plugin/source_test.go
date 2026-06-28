package plugin

import (
	"context"
	"io"
	"testing"
)

func TestReadBatchEmitsConfiguredCountThenEOF(t *testing.T) {
	s := New()
	if err := s.Init(context.Background(), []byte(`{"message":"hi","count":3}`)); err != nil {
		t.Fatalf("init: %v", err)
	}
	for i := 0; i < 3; i++ {
		b, err := s.ReadBatch()
		if err != nil {
			t.Fatalf("batch %d: unexpected err %v", i, err)
		}
		if got := b.(map[string]string)["message"]; got != "hi" {
			t.Fatalf("batch %d: want message hi, got %s", i, got)
		}
	}
	if _, err := s.ReadBatch(); err != io.EOF {
		t.Fatalf("want io.EOF after count batches, got %v", err)
	}
}

func TestReadBatchDefaultsCountToThree(t *testing.T) {
	s := New()
	if err := s.Init(context.Background(), nil); err != nil {
		t.Fatalf("init: %v", err)
	}
	var n int
	for {
		_, err := s.ReadBatch()
		if err != nil {
			break
		}
		n++
		if n > 1000 {
			t.Fatal("default count never terminated (infinite source?)")
		}
	}
	if n != 3 {
		t.Fatalf("default count: want 3 batches, got %d", n)
	}
}
