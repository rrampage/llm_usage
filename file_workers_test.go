package main

import (
	"errors"
	"testing"
)

func TestParseFilesStopsOnMergeError(t *testing.T) {
	stop := errors.New("stop")
	next := 0
	err := parseFiles(100, 2, func(_ *lineReader, i int) int { return i }, func(i, result int) error {
		if i != next || result != i {
			t.Fatalf("expected %d, got index %d and result %d", next, i, result)
		}
		next++
		if next == 13 {
			return stop
		}
		return nil
	})
	if err != stop || next != 13 {
		t.Fatalf("merged %d files, error %v", next, err)
	}
}
