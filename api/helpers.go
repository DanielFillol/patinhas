package api

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/DanielFillol/patinhas/models"
	"github.com/google/uuid"
)

type resConfig struct {
	Name       string
	Searchable []string
	ZeroPtr    func() any
	SlicePtr   func() any
}

func resourceMap() map[string]resConfig {
	return map[string]resConfig{
		// Dimensões / Apoio
		"discount_types":       cfg[models.DiscountType]([]string{"code", "Name"}),
		"amount_packaging":     cfg[models.AmountPackaging]([]string{"code", "Name"}),
		"pricing_models":       cfg[models.PricingModel]([]string{"code", "Name"}),
		"packaging":            cfg[models.Packaging]([]string{"code", "Name"}),
		"material_kinds":       cfg[models.MaterialKind]([]string{"code", "Name"}),
		"service_types":        cfg[models.ServiceType]([]string{"code", "Name"}),
		"billing_deadlines":    cfg[models.BillingDeadline]([]string{"description"}),
		"client_types":         cfg[models.ClientType]([]string{"code", "Name"}),
		"billing_compositions": cfg[models.BillingComposition]([]string{"code", "Name"}),
		"address_zones":        cfg[models.AddressZone]([]string{"code", "Name", "region"}),
		"freight_matrix":       cfg[models.FreightMatrix]([]string{}),

		// Centrais
		"clients":            cfg[models.Client]([]string{"document", "legal_name", "fantasy_name", "billing_email", "status"}),
		"client_contacts":    cfg[models.ClientContact]([]string{"Name", "email", "phone", "role"}),
		"establishments":     cfg[models.Establishment]([]string{"cnpj", "Name", "address_city", "address_state", "status"}),
		"contracts":          cfg[models.Contract]([]string{"status", "payment_terms", "invoice_grouping"}),
		"services":           cfg[models.Service]([]string{"segment"}),
		"service_agreements": cfg[models.ServiceAgreement]([]string{"status"}),

		// Calendário
		"business_calendar": cfg[models.BusinessCalendar]([]string{"region", "description"}),
		"billing_rules":     cfg[models.BillingRule]([]string{"roll_strategy"}),

		// Operação
		"collections": cfg[models.Collection]([]string{"status"}),
		"weighings":   cfg[models.Weighing]([]string{"ticket_number"}),

		// Pricing & Discounts
		"pricing":              cfg[models.Pricing]([]string{"currency"}),
		"discounts":            cfg[models.Discount]([]string{"apply_by"}),
		"discount_assignments": cfg[models.DiscountAssignment]([]string{}),

		// Transações / Billing
		"transactions": cfg[models.Transaction]([]string{"status", "notes"}),
		"orders":       cfg[models.Order]([]string{"billing_period", "status", "invoice_number"}),
		"order_items":  cfg[models.OrderItem]([]string{"description"}),

		// Financeiro
		"receivables":  cfg[models.Receivable]([]string{"status", "payment_method"}),
		"credit_notes": cfg[models.CreditNote]([]string{"reason", "note_number"}),

		// Integrações & Auditoria
		"integration_events":   cfg[models.IntegrationEvent]([]string{"entity", "event", "status"}),
		"integration_mappings": cfg[models.IntegrationMapping]([]string{"system", "local_entity", "remote_id"}),
		"audit_trail":          cfg[models.AuditTrail]([]string{"entity", "action", "actor_type"}),
	}
}

func cfg[T any](searchable []string) resConfig {
	return resConfig{
		Name:       fmt.Sprintf("%T", *new(T)),
		Searchable: searchable,
		ZeroPtr: func() any {
			var x T
			return &x
		},
		SlicePtr: func() any {
			var xs []T
			return &xs
		},
	}
}

func asInt(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func sortCol(s string) string {
	parts := strings.Fields(s)
	if len(parts) == 0 {
		return "created_at"
	}
	return parts[0]
}
func isDesc(s string) bool {
	return strings.Contains(strings.ToLower(s), "desc")
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func setID(obj any, id uuid.UUID) {
	switch v := obj.(type) {
	case *models.DiscountType:
		v.ID = id
	case *models.AmountPackaging:
		v.ID = id
	case *models.PricingModel:
		v.ID = id
	case *models.Packaging:
		v.ID = id
	case *models.MaterialKind:
		v.ID = id
	case *models.ServiceType:
		v.ID = id
	case *models.BillingDeadline:
		v.ID = id
	case *models.ClientType:
		v.ID = id
	case *models.BillingComposition:
		v.ID = id
	case *models.AddressZone:
		v.ID = id
	case *models.FreightMatrix:
		v.ID = id
	case *models.Client:
		v.ID = id
	case *models.ClientContact:
		v.ID = id
	case *models.Establishment:
		v.ID = id
	case *models.Contract:
		v.ID = id
	case *models.Service:
		v.ID = id
	case *models.ServiceAgreement:
		v.ID = id
	case *models.BusinessCalendar:
		v.ID = id
	case *models.BillingRule:
		v.ID = id
	case *models.Collection:
		v.ID = id
	case *models.Weighing:
		v.ID = id
	case *models.Pricing:
		v.ID = id
	case *models.Discount:
		v.ID = id
	case *models.DiscountAssignment:
		v.ID = id
	case *models.Transaction:
		v.ID = id
	case *models.Order:
		v.ID = id
	case *models.OrderItem:
		v.ID = id
	case *models.Receivable:
		v.ID = id
	case *models.CreditNote:
		v.ID = id
	case *models.IntegrationEvent:
		v.ID = id
	case *models.IntegrationMapping:
		v.ID = id
	case *models.AuditTrail:
		v.ID = id
	}
}
