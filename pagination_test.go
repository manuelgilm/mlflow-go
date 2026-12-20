package mlflow

import (
	"context"
	"errors"
	"testing"
)

func TestCollectDrainsPages(t *testing.T) {
	pages := []struct {
		items []int
		next  string
	}{
		{[]int{1, 2}, "p2"},
		{[]int{3}, "p3"},
		{[]int{4}, ""},
	}
	idx := 0
	fetch := func(ctx context.Context, token string) ([]int, string, error) {
		p := pages[idx]
		idx++
		return p.items, p.next, nil
	}

	got, err := collect(context.Background(), fetch)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 2, 3, 4}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestCollectStopsOnError(t *testing.T) {
	fetch := func(ctx context.Context, token string) ([]int, string, error) {
		return nil, "", errors.New("boom")
	}
	if _, err := collect(context.Background(), fetch); err == nil {
		t.Fatal("expected error")
	}
}

func TestCollectStopsOnEmptyPage(t *testing.T) {
	// A server that keeps returning a token but no items must not loop forever.
	calls := 0
	fetch := func(ctx context.Context, token string) ([]int, string, error) {
		calls++
		return nil, "same-token", nil
	}
	got, err := collect(context.Background(), fetch)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}
