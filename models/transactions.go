package models

import "github.com/google/uuid"

// ---------- Transações de Faturamento ----------
type Transaction struct {
	Base
	ServiceAgreementID uuid.UUID  `json:"service_agreement_id" gorm:"type:uuid;index"`
	CollectionID       *uuid.UUID `json:"collection_id" gorm:"type:uuid"`
	PricingID          uuid.UUID  `json:"pricing_id" gorm:"type:uuid"`
	BaseQty            float64    `json:"base_qty"`
	UnitPrice          float64    `json:"unit_price"`
	DiscountTotal      float64    `json:"discount_total"`
	SurchargeTotal     float64    `json:"surcharge_total"`
	Subtotal           float64    `json:"subtotal"`
	Notes              *string    `json:"notes"`
	Status             string     `json:"status"`
}
