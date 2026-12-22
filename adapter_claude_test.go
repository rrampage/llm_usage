package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestClaudeProjection(t *testing.T) {
	var scratch []byte
	for _, line := range []string{
		`{"timestamp":"2026-01-01","sessionId":"s","requestId":"r","isSidechain":true,"cwd":"a\\b","costUSD":"1.25","message":{"id":"a","content":[{"text":"usage \"x\""}],"model":"m","usage":{"input_tokens":"42","output_tokens":5,"cache_read_input_tokens":3,"cache_creation_input_tokens":7,"iterations":[{"type":"advisor_message","model":"m","input_tokens":1}]}}}`,
		`{"MESSAGE":{"MODEL":"x","usage":{"input_tokens":1}},"message":{"id":"y"},"other":{"usage":42}}`,
		`{"message":{"\u0069d":"escaped","usage":null},"costUSD":null}`,
		`{"message":null,"ignored":[{},[],null,false,true,-0.25e+7]}`,
		`{"message":{"usage":{}},"unknown":[1,]}`,
		`{"message":{"usage":{},"content":{"a":true,}}}`,
		`{"message":{"usage":{},"content":"bad\q"}}`,
		`{"message":{"usage":{"input_tokens":"negative"}}}`,
		`{"message":{"usage":{}}} trailing`,
	} {
		var got, want claudeLine
		err := parseClaudeLine([]byte(line), &scratch, &got)
		ref := json.Unmarshal([]byte(line), &want)
		if (err == nil) != (ref == nil) || err != nil && err.Error() != ref.Error() || err == nil && !reflect.DeepEqual(got, want) {
			t.Errorf("projection differs for %s: got %+v (%v), want %+v (%v)", line, got, err, want, ref)
		}
	}
}

func TestClaudeOrderedMerge(t *testing.T) {
	root := t.TempDir()
	write := func(name, line string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(line), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const first = `{"timestamp":"2026-01-01T00:00:00Z","sessionId":"s","requestId":"r","message":{"id":"a","model":"first","usage":{"input_tokens":4,"iterations":[{"type":"advisor_message","model":"advisor","input_tokens":1}]}}}`
	const broken = `{"message":{"usage":}`
	write("a.jsonl", first+"\n"+broken)
	write("b.jsonl", strings.Replace(first, "first", "second", 1)+"\n"+broken)
	write("c.jsonl", strings.Replace(strings.Replace(first, `"requestId":"r"`, `"requestId":"other","isSidechain":true`, 1), ":4", ":8", 1))
	ctx := &LoadContext{Stats: map[string]*ParseStats{}}
	var models []string
	err := (claudeHarness{}).Load(ctx, []string{root}, func(e Event) error {
		models = append(models, e.Model)
		return nil
	})
	if err != nil || strings.Join(models, ",") != "first,advisor" {
		t.Fatalf("models %v, err %v", models, err)
	}
	want := ParseStats{Files: 3, Lines: 5, Malformed: 2, Emitted: 2, Deduplicated: 4, ReplaySkipped: 2}
	if got := *ctx.stat("claude"); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	ctx = &LoadContext{Strict: true, Stats: map[string]*ParseStats{}}
	err = (claudeHarness{}).Load(ctx, []string{root}, func(Event) error { t.Fatal("unexpected emit"); return nil })
	if err == nil || !strings.Contains(err.Error(), "a.jsonl:2:") {
		t.Fatalf("first error = %v", err)
	}
}
