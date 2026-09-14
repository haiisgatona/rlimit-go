package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunReadsJSONLines(t *testing.T) {
	input := strings.Join([]string{
		`{"key":"alpha","cost":2}`,
		`{"key":"alpha","cost":2}`,
		`{"key":"beta"}`,
		``,
	}, "\n")
	var out bytes.Buffer
	err := run([]string{"--rate", "1", "--burst", "2"}, strings.NewReader(input), &out)
	if err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Rate != 1 || got.Burst != 2 {
		t.Fatalf("unexpected config: %+v", got)
	}
	if got.RejectedTotal != 1 {
		t.Fatalf("unexpected rejected total: %d", got.RejectedTotal)
	}
	if len(got.Keys) != 2 {
		t.Fatalf("unexpected keys: %+v", got.Keys)
	}
	if got.Keys[0].Key != "alpha" || got.Keys[0].Allowed != 1 || got.Keys[0].Rejected != 1 {
		t.Fatalf("unexpected alpha: %+v", got.Keys[0])
	}
	if got.Keys[1].Key != "beta" || got.Keys[1].Allowed != 1 {
		t.Fatalf("unexpected beta: %+v", got.Keys[1])
	}
}

func TestRunRejectsMissingKey(t *testing.T) {
	err := run(nil, strings.NewReader(`{"cost":1}`+"\n"), &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "key is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunRejectsBadFlag(t *testing.T) {
	err := run([]string{"--rate", "0"}, strings.NewReader(""), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "rate must be positive") {
		t.Fatalf("unexpected error: %v", err)
	}
}
