package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Job struct {
	ID       string     `json:"id"`
	Endpoint string     `json:"endpoint"`
	Priority int        `json:"priority"`
	AddedAt  time.Time  `json:"added_at"`
	DoneAt   *time.Time `json:"done_at,omitempty"`
	Status   string     `json:"status"`
}

type Run struct {
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	Processed  int       `json:"processed"`
}

type Store struct {
	Jobs []Job `json:"jobs"`
	Runs []Run `json:"runs"`
}

type StatsResult struct {
	Pending    int
	Done       int
	Throughput float64
}

func LoadStore(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Store{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read store: %w", err)
	}
	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, fmt.Errorf("decode store: %w", err)
	}
	return &store, nil
}

func SaveStore(path string, store *Store) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create store dir: %w", err)
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return fmt.Errorf("encode store: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write store: %w", err)
	}
	return nil
}

func (s *Store) Add(jobs []Job) (added int, skipped int) {
	seen := make(map[string]bool, len(s.Jobs))
	for _, job := range s.Jobs {
		seen[job.ID] = true
	}
	for _, job := range jobs {
		if seen[job.ID] {
			skipped++
			continue
		}
		seen[job.ID] = true
		s.Jobs = append(s.Jobs, job)
		added++
	}
	return added, skipped
}

func (s *Store) PopPending(now time.Time) (Job, bool) {
	index := -1
	for i := range s.Jobs {
		if s.Jobs[i].Status != "pending" {
			continue
		}
		if index == -1 || better(s.Jobs[i], s.Jobs[index]) {
			index = i
		}
	}
	if index == -1 {
		return Job{}, false
	}
	job := s.Jobs[index]
	job.Status = "done"
	job.DoneAt = &now
	s.Jobs[index] = job
	return job, true
}

func better(a, b Job) bool {
	if a.Priority != b.Priority {
		return a.Priority > b.Priority
	}
	if !a.AddedAt.Equal(b.AddedAt) {
		return a.AddedAt.Before(b.AddedAt)
	}
	return a.ID < b.ID
}

func (s *Store) RecordRun(started, finished time.Time, processed int) {
	if processed <= 0 {
		return
	}
	s.Runs = append(s.Runs, Run{StartedAt: started, FinishedAt: finished, Processed: processed})
}

func (s *Store) Stats() StatsResult {
	result := StatsResult{}
	var seconds float64
	var processed int
	for _, job := range s.Jobs {
		if job.Status == "pending" {
			result.Pending++
		} else {
			result.Done++
		}
	}
	for _, run := range s.Runs {
		duration := run.FinishedAt.Sub(run.StartedAt).Seconds()
		if duration > 0 && run.Processed > 0 {
			seconds += duration
			processed += run.Processed
		}
	}
	if seconds > 0 {
		result.Throughput = float64(processed) / seconds
	}
	return result
}

type Case struct {
	ID       string
	Endpoint string
}

func ParseCases(r io.Reader) ([]Case, error) {
	scanner := bufio.NewScanner(r)
	cases := make([]Case, 0)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("line %d: expected case=endpoint", lineNo)
		}
		id := strings.TrimSpace(parts[0])
		endpoint := strings.TrimSpace(parts[1])
		if id == "" || endpoint == "" {
			return nil, fmt.Errorf("line %d: empty case id or endpoint", lineNo)
		}
		cases = append(cases, Case{ID: id, Endpoint: endpoint})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read cases: %w", err)
	}
	return cases, nil
}
