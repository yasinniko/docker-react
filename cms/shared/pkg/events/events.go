package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// DomainEvent is the base interface for all CMS events (event sourcing).
type DomainEvent interface {
	EventType() string
	AggregateID() uuid.UUID
	OccurredAt() time.Time
}

// Envelope wraps events for the event bus / outbox.
type Envelope struct {
	ID            uuid.UUID       `json:"id"`
	EventType     string          `json:"event_type"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   uuid.UUID       `json:"aggregate_id"`
	CorrelationID uuid.UUID       `json:"correlation_id"`
	CausationID   *uuid.UUID      `json:"causation_id,omitempty"`
	Payload       json.RawMessage `json:"payload"`
	RecordedAt    time.Time       `json:"recorded_at"`
	ContentHash   string          `json:"content_hash"`
	PreviousHash  string          `json:"previous_hash,omitempty"`
}

// AssetValuedEvent emitted when an asset is revalued.
type AssetValuedEvent struct {
	AssetID      uuid.UUID `json:"asset_id"`
	GrossValue   string    `json:"gross_value"`
	HaircutPct   string    `json:"haircut_pct"`
	NetValue     string    `json:"net_value"`
	Source       string    `json:"source"`
	RecordedAt   time.Time `json:"recorded_at"`
}

func (e AssetValuedEvent) EventType() string     { return "AssetValued" }
func (e AssetValuedEvent) AggregateID() uuid.UUID  { return e.AssetID }
func (e AssetValuedEvent) OccurredAt() time.Time   { return e.RecordedAt }

// MarginLevelChangedEvent emitted when LTV breaches a threshold.
type MarginLevelChangedEvent struct {
	AgreementID     uuid.UUID `json:"agreement_id"`
	LoanAccountID   uuid.UUID `json:"loan_account_id"`
	PreviousLevel   string    `json:"previous_level"`
	NewLevel        string    `json:"new_level"`
	CurrentLTVPct   string    `json:"current_ltv_pct"`
	CorrelationID   uuid.UUID `json:"correlation_id"`
	RecordedAt      time.Time `json:"recorded_at"`
}

func (e MarginLevelChangedEvent) EventType() string    { return "MarginLevelChanged" }
func (e MarginLevelChangedEvent) AggregateID() uuid.UUID { return e.AgreementID }
func (e MarginLevelChangedEvent) OccurredAt() time.Time  { return e.RecordedAt }

// CollateralReleasedEvent emitted on gradual/linear release.
type CollateralReleasedEvent struct {
	AllocationID  uuid.UUID `json:"allocation_id"`
	ReleasedAmt   string    `json:"released_amount"`
	ReleasedPct   string    `json:"released_pct"`
	RecordedAt    time.Time `json:"recorded_at"`
}

func (e CollateralReleasedEvent) EventType() string    { return "CollateralReleased" }
func (e CollateralReleasedEvent) AggregateID() uuid.UUID { return e.AllocationID }
func (e CollateralReleasedEvent) OccurredAt() time.Time  { return e.RecordedAt }
