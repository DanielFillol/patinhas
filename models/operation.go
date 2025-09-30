package models

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Operação ----------
type Collection struct {
	Base
	ServiceAgreementID uuid.UUID  `json:"service_agreement_id" gorm:"type:uuid;index"`
	Datetime           time.Time  `json:"datetime"`
	Quantity           float64    `json:"quantity"`
	Unit               string     `json:"unit"`
	PackagingTypeID    *uuid.UUID `json:"packaging_type_id" gorm:"type:uuid"`
	MaterialKindID     *uuid.UUID `json:"material_kind_id" gorm:"type:uuid"`
	EvidenceURL        *string    `json:"evidence_url"`
	Status             string     `json:"status"`
}

type Weighing struct {
	Base
	CollectionID uuid.UUID  `json:"collection_id" gorm:"type:uuid;index"`
	Gross        float64    `json:"gross"`
	Tare         float64    `json:"tare"`
	Net          float64    `json:"net"`
	ScaleID      *uuid.UUID `json:"scale_id" gorm:"type:uuid"`
	TicketNumber *string    `json:"ticket_number"`
}
