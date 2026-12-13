package main

import (
	"bytes"
	"os"
	"path/filepath"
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

func TestStatsThroughput(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	store := &Store{Jobs: []Job{
		{ID: "pending", Status: "pending"},
		{ID: "done", Status: "done"},
	}}
	store.RecordRun(base, base.Add(2*time.Second), 4)
	store.RecordRun(base.Add(3*time.Second), base.Add(5*time.Second), 6)
	stats := store.Stats()
	if stats.Pending != 1 || stats.Done != 1 {
		t.Fatalf("counts pending=%d done=%d", stats.Pending, stats.Done)
	}
	if stats.Throughput != 2.5 {
		t.Fatalf("throughput=%v, want 2.5", stats.Throughput)
	}
}

func TestStatsEmpty(t *testing.T) {
	store := &Store{}
	stats := store.Stats()
	if stats.Pending != 0 || stats.Done != 0 || stats.Throughput != 0 {
		t.Fatalf("unexpected empty stats: %#v", stats)
	}
}

func TestRunAddAcceptsFlagAfterFile(t *testing.T) {
	dir := t.TempDir()
	casePath := filepath.Join(dir, "cases.ini")
	storePath := filepath.Join(dir, "queue.json")
	if err := os.WriteFile(casePath, []byte("block-height=node-a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := run([]string{"add", casePath, "--prio", "5", "--store", storePath}, &out, &errOut); err != nil {
		t.Fatalf("run add: %v (%s)", err, errOut.String())
	}
	store, err := LoadStore(storePath)
	if err != nil {
		t.Fatal(err)
	}
	if len(store.Jobs) != 1 || store.Jobs[0].Priority != 5 {
		t.Fatalf("unexpected jobs: %#v", store.Jobs)
	}
}
