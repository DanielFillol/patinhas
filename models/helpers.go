package models

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Dimensões / Apoio ----------

type DiscountType struct {
	Base
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"Name"`
}

type AmountPackaging struct {
	Base
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"Name"`
}

type PricingModel struct {
	Base
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"Name"`
}

type Packaging struct {
	Base
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"Name"`
}

type MaterialKind struct {
	Base
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"Name"`
}

type ServiceType struct {
	Base
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"Name"`
}

type BillingDeadline struct {
	Base
	DaysAfterPeriodEnd int    `json:"days_after_period_end"`
	Description        string `json:"description"`
}

type ClientType struct {
	Base
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"Name"`
}

type BillingComposition struct {
	Base
	Code string `json:"code" gorm:"uniqueIndex"`
	Name string `json:"Name"`
}

type AddressZone struct {
	Base
	Code   string `json:"code" gorm:"uniqueIndex"`
	Name   string `json:"Name"`
	Region string `json:"region"`
}

type FreightMatrix struct {
	Base
	OriginZoneID uuid.UUID  `json:"origin_zone_id" gorm:"type:uuid"`
	DestZoneID   uuid.UUID  `json:"dest_zone_id"   gorm:"type:uuid"`
	MinFee       *float64   `json:"min_fee"`
	PerKM        *float64   `json:"per_km"`
	PerKG        *float64   `json:"per_kg"`
	SlabRules    *string    `json:"slab_rules_json"`
	ValidFrom    time.Time  `json:"valid_from"`
	ValidTo      *time.Time `json:"valid_to"`
}
