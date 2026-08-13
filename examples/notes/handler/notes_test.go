package handler

import "testing"

func TestStore(t *testing.T) {
	s := NewStore()
	s.Create(Note{ID: "1", Title: "hi", Body: "body"})
	n, ok := s.Get("1")
	if !ok || n.Title != "hi" {
		t.Fatalf("get failed: %+v", n)
	}
	if len(s.List()) != 1 {
		t.Fatalf("list size")
	}
}
