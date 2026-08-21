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
	open := []PlanState{PlanDraft, PlanApproved, PlanExecuting}
	for _, s := range open {
		if !s.Open() || s.Terminal() {
			t.Fatalf("expected %q open and non-terminal", s)
		}
	}
	terminal := []PlanState{PlanCompleted, PlanCancelled}
	for _, s := range terminal {
		if s.Open() || !s.Terminal() {
			t.Fatalf("expected %q terminal and not open", s)
		}
	}
}
