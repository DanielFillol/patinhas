package models

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Financeiro ----------
type Receivable struct {
	Base
	OrderID       uuid.UUID  `json:"order_id" gorm:"type:uuid;index"`
	InstallmentNo *int       `json:"installment_no"`
	DueDate       time.Time  `json:"due_date"`
	Amount        float64    `json:"amount"`
	Status        string     `json:"status"` // open, partial, paid, overdue, canceled
	PaymentDate   *time.Time `json:"payment_date"`
	PaymentMethod string     `json:"payment_method"`
	NSU           *string    `json:"nsu"`
	OurNumber     *string    `json:"our_number"`
}

type CreditNote struct {
	Base
	OrderID    *uuid.UUID `json:"order_id" gorm:"type:uuid"`
	Reason     string     `json:"reason"`
	Amount     float64    `json:"amount"`
	NoteNumber *string    `json:"note_number"`
	IssuedAt   time.Time  `json:"issued_at"`
}
