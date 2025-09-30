package models

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Orders / Itens ----------
type Order struct {
	Base
	ClientID        uuid.UUID  `json:"client_id" gorm:"type:uuid;index"`
	ContractID      uuid.UUID  `json:"contract_id" gorm:"type:uuid;index"`
	BillingPeriod   string     `json:"billing_period" gorm:"index"` // YYYY-MM
	InvoiceGrouping string     `json:"invoice_grouping"`
	EstablishmentID *uuid.UUID `json:"establishment_id" gorm:"type:uuid"`
	TotalGross      float64    `json:"total_gross"`
	TotalDiscount   float64    `json:"total_discount"`
	TotalNet        float64    `json:"total_net"`
	Status          string     `json:"status" gorm:"index"` // pending, sent_erp, invoiced, paid, canceled, error
	InvoiceNumber   *string    `json:"invoice_number"`
	InvoiceURL      *string    `json:"invoice_url"`
	S3InvoicePDFKey *string    `json:"s3_invoice_pdf_key"`
	BillURL         *string    `json:"bill_url"`
	BillBarCode     *string    `json:"bill_bar_code"`
	S3BillPDFKey    *string    `json:"s3_bill_pdf_key"`
	PaymentStatus   string     `json:"payment_status"` // pending, partial, paid, overdue
	PaymentDate     *time.Time `json:"payment_date"`
	PaymentValue    *float64   `json:"payment_value"`
	ExternalRef     *string    `json:"external_ref"`
	StatementURL    *string    `json:"statement_url"`
}

type OrderItem struct {
	Base
	OrderID       uuid.UUID `json:"order_id" gorm:"type:uuid;index"`
	TransactionID uuid.UUID `json:"transaction_id" gorm:"type:uuid;index"`
	Description   string    `json:"description"`
	Qty           float64   `json:"qty"`
	UnitPrice     float64   `json:"unit_price"`
	Discount      float64   `json:"discount"`
	Subtotal      float64   `json:"subtotal"`
}
