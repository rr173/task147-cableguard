package model

type StationStatus string

const (
	StationOnline   StationStatus = "online"
	StationDegraded StationStatus = "degraded"
	StationOffline  StationStatus = "offline"
)

func (s StationStatus) Valid() bool {
	return s == StationOnline || s == StationDegraded || s == StationOffline
}

type SegmentStatus string

const (
	SegmentHealthy  SegmentStatus = "healthy"
	SegmentSuspect  SegmentStatus = "suspect"
	SegmentIsolated SegmentStatus = "isolated"
	SegmentFaulted  SegmentStatus = "faulted"
)

func (s SegmentStatus) Valid() bool {
	return s == SegmentHealthy || s == SegmentSuspect || s == SegmentIsolated || s == SegmentFaulted
}
// Available reports whether a segment can be traversed as a live link.
// An isolated segment is taken out of service and must not be treated as
// passable, otherwise protection-circuit risk goes unreported.
func (s SegmentStatus) Available() bool { return s == SegmentHealthy || s == SegmentSuspect }

type FeedState string

const (
	FeedEnabled  FeedState = "enabled"
	FeedLimited  FeedState = "limited"
	FeedDisabled FeedState = "disabled"
)

func (s FeedState) Valid() bool     { return s == FeedEnabled || s == FeedLimited || s == FeedDisabled }
func (s FeedState) Available() bool { return s == FeedEnabled || s == FeedLimited }

type CircuitState string

const (
	CircuitProtected CircuitState = "protected"
	CircuitAtRisk    CircuitState = "at_risk"
	CircuitIsolated  CircuitState = "isolated"
	CircuitRestoring CircuitState = "restoring"
)

func (s CircuitState) Valid() bool {
	return s == CircuitProtected || s == CircuitAtRisk || s == CircuitIsolated || s == CircuitRestoring
}

type TargetType string

const (
	TargetStation TargetType = "station"
	TargetSegment TargetType = "segment"
	TargetFeed    TargetType = "feed"
	TargetCircuit TargetType = "circuit"
)

func (s TargetType) Valid() bool {
	return s == TargetStation || s == TargetSegment || s == TargetFeed || s == TargetCircuit
}

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

func (s Severity) Valid() bool {
	return s == SeverityInfo || s == SeverityWarning || s == SeverityCritical
}
func (s Severity) Weight() int64 {
	if s == SeverityCritical {
		return 100
	}
	if s == SeverityWarning {
		return 40
	}
	return 10
}

type AlarmState string

const (
	AlarmOpen         AlarmState = "open"
	AlarmAcknowledged AlarmState = "acknowledged"
	AlarmCleared      AlarmState = "cleared"
)

func (s AlarmState) Valid() bool {
	return s == AlarmOpen || s == AlarmAcknowledged || s == AlarmCleared
}

type PlanState string

const (
	PlanDraft     PlanState = "draft"
	PlanApproved  PlanState = "approved"
	PlanExecuting PlanState = "executing"
	PlanCompleted PlanState = "completed"
	PlanCancelled PlanState = "cancelled"
)

func (s PlanState) Valid() bool {
	return s == PlanDraft || s == PlanApproved || s == PlanExecuting || s == PlanCompleted || s == PlanCancelled
}
func (s PlanState) Terminal() bool { return s == PlanCompleted || s == PlanCancelled }

type ActionKind string

const (
	ActionIsolateSegment ActionKind = "isolate_segment"
	ActionLimitFeed      ActionKind = "limit_feed"
	ActionRerouteCircuit ActionKind = "reroute_circuit"
	ActionRestoreSegment ActionKind = "restore_segment"
)

func (s ActionKind) Valid() bool {
	return s == ActionIsolateSegment || s == ActionLimitFeed || s == ActionRerouteCircuit || s == ActionRestoreSegment
}

type ActionState string

const (
	ActionPending ActionState = "pending"
	ActionApplied ActionState = "applied"
	ActionSkipped ActionState = "skipped"
)

func (s ActionState) Valid() bool {
	return s == ActionPending || s == ActionApplied || s == ActionSkipped
}
