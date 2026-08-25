package hashi

import "testing"

func TestNewClient(t *testing.T) {
	client, err := NewClient("http://localhost:8000")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if client == nil {
		t.Fatal("expected client, got nil")
	}
}