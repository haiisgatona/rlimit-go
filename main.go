package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type event struct {
	Key  string  `json:"key"`
	Cost float64 `json:"cost"`
}

type report struct {
	Rate          float64     `json:"rate"`
	Burst         float64     `json:"burst"`
	Keys          []KeyCounts `json:"keys"`
	RejectedTotal int         `json:"rejected_total"`
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "rlimit:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("rlimit", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	rate := fs.Float64("rate", 5, "tokens added per second")
	burst := fs.Float64("burst", 10, "maximum tokens per key")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rate <= 0 {
		return fmt.Errorf("rate must be positive")
	}
	if *burst < 1 {
		return fmt.Errorf("burst must be at least 1")
	}

	limiter := NewLimiter(*rate, *burst)
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var ev event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			return fmt.Errorf("line %d: %w", lineNo, err)
		}
		if ev.Key == "" {
			return fmt.Errorf("line %d: key is required", lineNo)
		}
		limiter.Allow(ev.Key, ev.Cost)
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	rep := report{
		Rate:          *rate,
		Burst:         *burst,
		Keys:          limiter.Counts(),
		RejectedTotal: limiter.RejectedTotal(),
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
