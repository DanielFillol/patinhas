package models

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Pricing & Discount ----------
type Pricing struct {
	Base
	ServiceID          *uuid.UUID `json:"service_id" gorm:"type:uuid"`
	ServiceAgreementID *uuid.UUID `json:"service_agreement_id" gorm:"type:uuid"`
	ClientID           *uuid.UUID `json:"client_id" gorm:"type:uuid"`
	EstablishmentID    *uuid.UUID `json:"establishment_id" gorm:"type:uuid"`
	MaterialKindID     *uuid.UUID `json:"material_kind_id" gorm:"type:uuid"`
	PackagingTypeID    *uuid.UUID `json:"packaging_type_id" gorm:"type:uuid"`
	PricingModelID     uuid.UUID  `json:"pricing_model_id" gorm:"type:uuid"`
	AmountPackagingID  *uuid.UUID `json:"amount_packaging_id" gorm:"type:uuid"`
	UnitPrice          *float64   `json:"unit_price"`
	FreightFee         *float64   `json:"freight_fee"`
	MinQuantityPrice   *float64   `json:"min_quantity_price"`
	Currency           string     `json:"currency"`
	ZoneID             *uuid.UUID `json:"zone_id" gorm:"type:uuid"`
	Priority           int        `json:"priority"`
	ValidFrom          time.Time  `json:"valid_from"`
	ValidTo            *time.Time `json:"valid_to"`
	Active             bool       `json:"active"`
}

type Discount struct {
	Base
	DiscountTypeID          uuid.UUID  `json:"discount_type_id" gorm:"type:uuid"`
	ApplyBy                 string     `json:"apply_by"` // percentual, valor
	Value                   float64    `json:"value"`
	ScopeClientID           *uuid.UUID `json:"scope_client_id" gorm:"type:uuid"`
	ScopeEstablishmentID    *uuid.UUID `json:"scope_establishment_id" gorm:"type:uuid"`
	ScopeServiceID          *uuid.UUID `json:"scope_service_id" gorm:"type:uuid"`
	ScopeServiceAgreementID *uuid.UUID `json:"scope_service_agreement_id" gorm:"type:uuid"`
	ScopeMaterialKindID     *uuid.UUID `json:"scope_material_kind_id" gorm:"type:uuid"`
	ScopePackagingTypeID    *uuid.UUID `json:"scope_packaging_type_id" gorm:"type:uuid"`
	Stackable               bool       `json:"stackable"`
	MaxCapValue             *float64   `json:"max_cap_value"`
	Priority                int        `json:"priority"`
	StartDate               time.Time  `json:"start_date"`
	EndDate                 *time.Time `json:"end_date"`
	Active                  bool       `json:"active"`
}

type DiscountAssignment struct {
	Base
	TransactionID uuid.UUID `json:"transaction_id" gorm:"type:uuid;index"`
	DiscountID    uuid.UUID `json:"discount_id" gorm:"type:uuid;index"`
	AppliedValue  float64   `json:"applied_value"`
}
