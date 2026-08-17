package pii

import "testing"

func TestProbeUnicodeMaskPreservesGapBetweenMatches(t *testing.T) {
	text := "13812345678....................13912345678"
	want := "138★★★★5678....................139★★★★5678"
	got := Redact(text, "★")
	if got.Text != want {
		t.Fatalf("text=%q want %q", got.Text, want)
	}
}
