package main

import (
	"strings"
	"testing"
	"time"
)

func TestParseCases(t *testing.T) {
	input := "# comment\nblock-height=node-a\n; skip\ntrace-call = node-b\n"
	cases, err := ParseCases(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseCases: %v", err)
	}
	if len(cases) != 2 {
		t.Fatalf("got %d cases, want 2", len(cases))
	}
	if cases[0].ID != "block-height" || cases[0].Endpoint != "node-a" {
		t.Fatalf("unexpected first case: %#v", cases[0])
	}
}

func TestParseCasesRejectsMalformedLine(t *testing.T) {
	_, err := ParseCases(strings.NewReader("missing-separator\n"))
	if err == nil {
		t.Fatal("expected error for malformed line")
	}
}

func TestAddDeduplicates(t *testing.T) {
	store := &Store{}
	added, skipped := store.Add([]Job{
		{ID: "a", Status: "pending"},
		{ID: "a", Status: "pending"},
		{ID: "b", Status: "pending"},
	})
	if added != 2 || skipped != 1 {
		t.Fatalf("added=%d skipped=%d, want 2 and 1", added, skipped)
	}
}

func TestPopPendingPriorityAndFIFO(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	store := &Store{Jobs: []Job{
		{ID: "low", Priority: 1, AddedAt: base, Status: "pending"},
		{ID: "high-late", Priority: 5, AddedAt: base.Add(time.Minute), Status: "pending"},
		{ID: "high-early", Priority: 5, AddedAt: base, Status: "pending"},
		{ID: "finished", Priority: 9, Status: "done"},
	}}
	order := make([]string, 0, 3)
	for {
		job, ok := store.PopPending(base.Add(2 * time.Minute))
		if !ok {
			break
		}
		order = append(order, job.ID)
	}
	want := []string{"high-early", "high-late", "low"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("order=%v, want %v", order, want)
	}
}
