package main

import "testing"

func TestSequenceWidth(t *testing.T) {
	for total, want := range map[int]int{1: 1, 9: 1, 10: 2, 99: 2, 100: 3, 1000: 4} {
		if got := sequenceWidth(total); got != want {
			t.Errorf("sequenceWidth(%d) = %d, want %d", total, got, want)
		}
	}
}

func TestParsePageRanges(t *testing.T) {
	got, err := parsePageRanges("1, 3, 5-7")
	if err != nil {
		t.Fatalf("parsePageRanges returned error: %v", err)
	}
	want := []pageRange{{from: 1, thru: 1}, {from: 3, thru: 3}, {from: 5, thru: 7}}
	if len(got) != len(want) {
		t.Fatalf("got %d ranges, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("range %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestParsePageRangesRejectsInvalidRange(t *testing.T) {
	for _, input := range []string{"0", "3-2", "1-2-3", "abc"} {
		if _, err := parsePageRanges(input); err == nil {
			t.Errorf("parsePageRanges(%q) returned nil error", input)
		}
	}
}
