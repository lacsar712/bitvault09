package slots

import "testing"

// Regression test for nil *Image safety.
// See runtime_test.go's TestNilImageSeriesName for the original repro;
// this file is intentionally standalone so it can be added without
// touching existing *_test.go files.

func TestNilImageSeriesNameNoPanic(t *testing.T) {
	var img *Image
	if got := img.SeriesName(); got != "" {
		t.Fatalf("nil Image SeriesName = %q, want empty", got)
	}
}

