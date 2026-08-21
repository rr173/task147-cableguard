package model

import "testing"

func TestValidationHelpers(t *testing.T) {
	if !ValidCode("SEG-01") || ValidCode("x") || ValidCode("bad space") {
		t.Fatal("code validation mismatch")
	}
	if !UniqueStrings([]string{"a", "b"}) || UniqueStrings([]string{"a", "a"}) {
		t.Fatal("unique string validation mismatch")
	}
	if SegmentFaulted.Available() || !SegmentHealthy.Available() {
		t.Fatal("segment availability mismatch")
	}
	if !FeedEnabled.Available() || !FeedLimited.Available() || FeedDisabled.Available() {
		t.Fatal("feed availability mismatch")
	}
}
