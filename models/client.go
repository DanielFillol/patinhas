package models

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Cadastros Centrais ----------
type Client struct {
	Base
	Document              string `json:"document" gorm:"index"`
	LegalName             string `json:"legal_name"`
	FantasyName           string `json:"fantasy_name"`
	TaxRegime             string `json:"tax_regime"`
	StateRegistration     string `json:"state_registration"`
	MunicipalRegistration string `json:"municipal_registration"`
	BillingEmail          string `json:"billing_email"`
	Status                string `json:"status" gorm:"index"` // active, inactive
}

type ClientContact struct {
	Base
	ClientID         uuid.UUID `json:"client_id" gorm:"type:uuid;index"`
	Name             string    `json:"Name"`
	Email            string    `json:"email"`
	Phone            string    `json:"phone"`
	Role             string    `json:"role"`
	IsBillingContact bool      `json:"is_billing_contact"`
}

type Establishment struct {
	Base
	ClientID            uuid.UUID `json:"client_id" gorm:"type:uuid;index"`
	CNPJ                string    `json:"cnpj"`
	IE                  string    `json:"ie"`
	Name                string    `json:"Name"`
	AddressStreet       string    `json:"address_street"`
	AddressNumber       string    `json:"address_number"`
	AddressComplement   string    `json:"address_complement"`
	AddressNeighborhood string    `json:"address_neighborhood"`
	AddressCity         string    `json:"address_city"`
	AddressState        string    `json:"address_state"`
	AddressZip          string    `json:"address_zip"`
	Latitude            *float64  `json:"latitude"`
	Longitude           *float64  `json:"longitude"`
	Status              string    `json:"status" gorm:"index"`
}

type Contract struct {
	Base
	ClientID        uuid.UUID  `json:"client_id" gorm:"type:uuid;index"`
	StartDate       time.Time  `json:"start_date"`
	EndDate         *time.Time `json:"end_date"`
	Status          string     `json:"status" gorm:"index"` // active, suspended, closed
	PaymentTerms    string     `json:"payment_terms"`
	InvoiceGrouping string     `json:"invoice_grouping"` // by_client, by_establishment, by_service, by_agreement
	PORequired      bool       `json:"po_required"`
	ToleranceRules  *string    `json:"tolerance_rules_json"`
}

type Service struct {
	Base
	ServiceTypeID         uuid.UUID  `json:"service_type_id" gorm:"type:uuid;index"`
	DefaultPricingModelID *uuid.UUID `json:"default_pricing_model_id" gorm:"type:uuid"`
	DefaultMaterialKindID *uuid.UUID `json:"default_material_kind_id" gorm:"type:uuid"`
	UnitOfMeasure         string     `json:"unit_of_measure"` // kg, unidade, m3, viagem
	TaxProfileID          *uuid.UUID `json:"tax_profile_id" gorm:"type:uuid"`
	Segment               string     `json:"segment"`
}

type ServiceAgreement struct {
	Base
	ContractID      uuid.UUID  `json:"contract_id" gorm:"type:uuid;index"`
	ServiceID       uuid.UUID  `json:"service_id" gorm:"type:uuid;index"`
	EstablishmentID uuid.UUID  `json:"establishment_id" gorm:"type:uuid;index"`
	ScheduleID      *uuid.UUID `json:"schedule_id" gorm:"type:uuid"`
	CostCenter      *string    `json:"cost_center"`
	PONumber        *string    `json:"po_number"`
	ActiveFrom      time.Time  `json:"active_from"`
	ActiveTo        *time.Time `json:"active_to"`
	Status          string     `json:"status"`
}
