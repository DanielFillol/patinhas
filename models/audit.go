package models

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Integrações & Auditoria ----------
type IntegrationEvent struct {
	Base
	Entity    string     `json:"entity"`
	EntityID  uuid.UUID  `json:"entity_id" gorm:"type:uuid;index"`
	Event     string     `json:"event"`
	Payload   *string    `json:"payload_json"`
	Attempts  int        `json:"attempts"`
	NextRunAt *time.Time `json:"next_run_at"`
	LastError *string    `json:"last_error"`
	Status    string     `json:"status"` // queued, running, done, error, dead_letter
}

type IntegrationMapping struct {
	Base
	System      string    `json:"system"` // omie, neofin, ...
	LocalEntity string    `json:"local_entity"`
	LocalID     uuid.UUID `json:"local_id" gorm:"type:uuid;index"`
	RemoteID    string    `json:"remote_id"`
	Extra       *string   `json:"extra_json"`
}

type AuditTrail struct {
	Base
	Entity    string     `json:"entity"`
	EntityID  uuid.UUID  `json:"entity_id" gorm:"type:uuid;index"`
	ActorType string     `json:"actor_type"` // user, system
	ActorID   *uuid.UUID `json:"actor_id" gorm:"type:uuid"`
	Action    string     `json:"action"`
	Before    *string    `json:"before_json"`
	After     *string    `json:"after_json"`
}
