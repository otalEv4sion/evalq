package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultStore = ".evalq/queue.json"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer, errOut io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: evalq <add|run|stats> [flags]")
	}
	switch args[0] {
	case "add":
		return runAdd(args[1:], out, errOut)
	case "run":
		return runRun(args[1:], out, errOut)
	case "stats":
		return runStats(args[1:], out, errOut)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runAdd(args []string, out io.Writer, errOut io.Writer) error {
	priority := 1
	storePath := defaultStore
	files := make([]string, 0)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--prio":
			if i+1 >= len(args) {
				return fmt.Errorf("--prio requires a value")
			}
			i++
			value, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("invalid --prio: %w", err)
			}
			priority = value
		case strings.HasPrefix(arg, "--prio="):
			value, err := strconv.Atoi(strings.TrimPrefix(arg, "--prio="))
			if err != nil {
				return fmt.Errorf("invalid --prio: %w", err)
			}
			priority = value
		case arg == "--store":
			if i+1 >= len(args) {
				return fmt.Errorf("--store requires a value")
			}
			i++
			storePath = args[i]
		case strings.HasPrefix(arg, "--store="):
			storePath = strings.TrimPrefix(arg, "--store=")
		case strings.HasPrefix(arg, "-"):
			return fmt.Errorf("unknown flag %q", arg)
		default:
			files = append(files, arg)
		}
	}
	if len(files) != 1 {
		return fmt.Errorf("usage: evalq add <cases.ini> --prio <n>")
	}
	file, err := os.Open(files[0])
	if err != nil {
		return fmt.Errorf("open cases: %w", err)
	}
	defer file.Close()
	cases, err := ParseCases(file)
	if err != nil {
		return err
	}
	store, err := LoadStore(storePath)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	jobs := make([]Job, 0, len(cases))
	for _, item := range cases {
		jobs = append(jobs, Job{
			ID:       item.ID,
			Endpoint: item.Endpoint,
			Priority: priority,
			AddedAt:  now,
			Status:   "pending",
		})
	}
	added, skipped := store.Add(jobs)
	if err := SaveStore(storePath, store); err != nil {
		return err
	}
	fmt.Fprintf(out, "queued %d jobs, skipped %d duplicates\n", added, skipped)
	return nil
}

func runRun(args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(errOut)
	limit := fs.Int("limit", 10, "maximum jobs to process")
	storePath := fs.String("store", defaultStore, "path to queue store")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *limit < 1 {
		return fmt.Errorf("limit must be at least 1")
	}
	store, err := LoadStore(*storePath)
	if err != nil {
		return err
	}
	started := time.Now().UTC()
	processed := 0
	for processed < *limit {
		_, ok := store.PopPending(time.Now().UTC())
		if !ok {
			break
		}
		processed++
	}
	finished := time.Now().UTC()
	store.RecordRun(started, finished, processed)
	if err := SaveStore(*storePath, store); err != nil {
		return err
	}
	if processed == 0 {
		fmt.Fprintln(out, "queue empty")
		return nil
	}
	elapsed := finished.Sub(started).Seconds()
	rate := 0.0
	if elapsed > 0 {
		rate = float64(processed) / elapsed
	}
	fmt.Fprintf(out, "processed %d jobs in %.3fs (%.1f jobs/s)\n", processed, elapsed, rate)
	return nil
}

func runStats(args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	fs.SetOutput(errOut)
	storePath := fs.String("store", defaultStore, "path to queue store")
	if err := fs.Parse(args); err != nil {
		return err
	}
	store, err := LoadStore(*storePath)
	if err != nil {
		return err
	}
	stats := store.Stats()
	fmt.Fprintf(out, "pending=%d done=%d throughput=%.2f jobs/s\n", stats.Pending, stats.Done, stats.Throughput)
	return nil
}
