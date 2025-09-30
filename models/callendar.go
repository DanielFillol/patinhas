package models

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Calendário & Regras ----------
type BusinessCalendar struct {
	Base
	Date        time.Time `json:"date" gorm:"index"`
	Region      string    `json:"region" gorm:"index"`
	IsWeekend   bool      `json:"is_weekend"`
	IsHoliday   bool      `json:"is_holiday"`
	Description string    `json:"description"`
}

type BillingRule struct {
	Base
	ServiceAgreementID uuid.UUID  `json:"service_agreement_id" gorm:"type:uuid;index"`
	AnchorDay          int        `json:"anchor_day"` // 1..31
	RollStrategy       string     `json:"roll_strategy"`
	SkipIfZero         bool       `json:"skip_if_zero"`
	BillingDeadlineID  *uuid.UUID `json:"billing_deadline_id" gorm:"type:uuid"`
}
