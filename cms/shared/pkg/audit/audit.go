package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Entry represents an immutable audit trail record.
type Entry struct {
	ID            uuid.UUID
	EntityType    string
	EntityID      uuid.UUID
	Action        string
	ActorID       *uuid.UUID
	BeforeState   json.RawMessage
	AfterState    json.RawMessage
	CorrelationID uuid.UUID
	RecordedAt    time.Time
	ContentHash   string
	PreviousHash  string
}

// Chain computes a hash-linked content hash for non-repudiation.
func Chain(previousHash string, entityType string, entityID uuid.UUID, action string, afterState any) (string, error) {
	payload, err := json.Marshal(afterState)
	if err != nil {
		return "", fmt.Errorf("marshal after state: %w", err)
	}
	raw := fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		previousHash, entityType, entityID.String(), action, string(payload), time.Now().UTC().Format(time.RFC3339Nano))
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:]), nil
}
