package model

import "time"

type LandingStation struct {
	ID        string        `json:"id"`
	Code      string        `json:"code"`
	Name      string        `json:"name"`
	Region    string        `json:"region"`
	Status    StationStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
}

type CableSegment struct {
	ID        string        `json:"id"`
	Code      string        `json:"code"`
	FromID    string        `json:"from_id"`
	ToID      string        `json:"to_id"`
	LengthKM  int64         `json:"length_km"`
	Capacity  int64         `json:"capacity"`
	Status    SegmentStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
}

type PowerFeed struct {
	ID        string    `json:"id"`
	StationID string    `json:"station_id"`
	Code      string    `json:"code"`
	Capacity  int64     `json:"capacity"`
	State     FeedState `json:"state"`
	CreatedAt time.Time `json:"created_at"`
}

type Circuit struct {
	ID         string       `json:"id"`
	Code       string       `json:"code"`
	Name       string       `json:"name"`
	Protected  bool         `json:"protected"`
	Status     CircuitState `json:"status"`
	SegmentIDs []string     `json:"segment_ids"`
	CreatedAt  time.Time    `json:"created_at"`
}

type Alarm struct {
	ID         string     `json:"id"`
	Source     string     `json:"source"`
	ExternalID string     `json:"external_id"`
	TargetType TargetType `json:"target_type"`
	TargetID   string     `json:"target_id"`
	Severity   Severity   `json:"severity"`
	Message    string     `json:"message"`
	State      AlarmState `json:"state"`
	OccurredAt time.Time  `json:"occurred_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type IsolationPlan struct {
	ID        string       `json:"id"`
	AlarmID   string       `json:"alarm_id"`
	State     PlanState    `json:"state"`
	RiskScore int64        `json:"risk_score"`
	Summary   string       `json:"summary"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	Actions   []PlanAction `json:"actions,omitempty"`
}

type PlanAction struct {
	ID         string      `json:"id"`
	PlanID     string      `json:"plan_id"`
	OrderNo    int64       `json:"order_no"`
	Kind       ActionKind  `json:"kind"`
	TargetType TargetType  `json:"target_type"`
	TargetID   string      `json:"target_id"`
	Reason     string      `json:"reason"`
	State      ActionState `json:"state"`
	CreatedAt  time.Time   `json:"created_at"`
}

type Event struct {
	ID        string    `json:"id"`
	Seq       int64     `json:"seq"`
	Kind      string    `json:"kind"`
	EntityID  string    `json:"entity_id"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

type Snapshot struct {
	Stations map[string]LandingStation
	Segments map[string]CableSegment
	Feeds    map[string]PowerFeed
	Circuits map[string]Circuit
	Alarms   map[string]Alarm
	Plans    map[string]IsolationPlan
	Events   []Event
}
