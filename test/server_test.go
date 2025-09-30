package test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/DanielFillol/patinhas/api"
	"github.com/DanielFillol/patinhas/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ---------- helpers de migração/semente ----------

func migrateAll(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.DiscountType{}, &models.AmountPackaging{}, &models.PricingModel{}, &models.Packaging{}, &models.MaterialKind{},
		&models.ServiceType{}, &models.BillingDeadline{}, &models.ClientType{}, &models.BillingComposition{},
		&models.AddressZone{}, &models.FreightMatrix{},
		&models.Client{}, &models.ClientContact{}, &models.Establishment{}, &models.Contract{}, &models.Service{}, &models.ServiceAgreement{},
		&models.BusinessCalendar{}, &models.BillingRule{},
		&models.Collection{}, &models.Weighing{},
		&models.Pricing{}, &models.Discount{}, &models.DiscountAssignment{},
		&models.Transaction{},
		&models.Order{}, &models.OrderItem{},
		&models.Receivable{}, &models.CreditNote{},
		&models.IntegrationEvent{}, &models.IntegrationMapping{}, &models.AuditTrail{},
	)
}

type seedIDs struct {
	ClientID        uuid.UUID
	EstablishmentID uuid.UUID
	ServiceTypeID   uuid.UUID
	ServiceID       uuid.UUID
	ContractID      uuid.UUID
	ServiceAgmtID   uuid.UUID
	PricingModelID  uuid.UUID
	PricingID       uuid.UUID
	CollectionID    uuid.UUID
	TransactionID   uuid.UUID
	OrderID         uuid.UUID
}

// cria cadastro mínimo para poder testar FKs dos recursos centrais
func seedCore(t *testing.T, r *gin.Engine, db *gorm.DB) seedIDs {
	// simples
	res := Do(t, r, http.MethodPost, "/api/service_types", map[string]any{"code": "REC", "Name": "Recorrente"}, nil)
	require.Equal(t, 201, res.Code)
	var st models.ServiceType
	MustJSON(t, res.Body, &st)

	res = Do(t, r, http.MethodPost, "/api/pricing_models", map[string]any{"code": "PESO", "Name": "Por Peso"}, nil)
	require.Equal(t, 201, res.Code)
	var pm models.PricingModel
	MustJSON(t, res.Body, &pm)

	// cliente
	res = Do(t, r, http.MethodPost, "/api/clients", map[string]any{
		"document": "12345678000199", "legal_name": "Cliente Musa SA", "fantasy_name": "Cliente Musa",
		"tax_regime": "simples", "billing_email": "fin@cliente.com", "status": "active",
	}, nil)
	require.Equal(t, 201, res.Code)
	var cli models.Client
	MustJSON(t, res.Body, &cli)

	// estabelecimento
	res = Do(t, r, http.MethodPost, "/api/establishments", map[string]any{
		"client_id": cli.ID, "cnpj": "12345678000199", "Name": "Filial Centro",
		"address_city": "SP", "address_state": "SP", "status": "active",
	}, nil)
	require.Equal(t, 201, res.Code)
	var est models.Establishment
	MustJSON(t, res.Body, &est)

	// serviço
	res = Do(t, r, http.MethodPost, "/api/services", map[string]any{
		"service_type_id": st.ID, "unit_of_measure": "kg", "segment": "RSU",
	}, nil)
	require.Equal(t, 201, res.Code)
	var svc models.Service
	MustJSON(t, res.Body, &svc)

	// contrato
	res = Do(t, r, http.MethodPost, "/api/contracts", map[string]any{
		"client_id": cli.ID, "start_date": "2025-01-01T00:00:00Z", "status": "active",
		"payment_terms": "30d", "invoice_grouping": "by_establishment",
	}, nil)
	require.Equal(t, 201, res.Code)
	var ctr models.Contract
	MustJSON(t, res.Body, &ctr)

	// agreement
	res = Do(t, r, http.MethodPost, "/api/service_agreements", map[string]any{
		"contract_id": ctr.ID, "service_id": svc.ID, "establishment_id": est.ID,
		"active_from": "2025-01-01T00:00:00Z", "status": "active",
	}, nil)
	require.Equal(t, 201, res.Code)
	var sa models.ServiceAgreement
	MustJSON(t, res.Body, &sa)

	// pricing
	res = Do(t, r, http.MethodPost, "/api/pricing", map[string]any{
		"service_agreement_id": sa.ID, "pricing_model_id": pm.ID, "currency": "BRL",
		"priority": 10, "valid_from": "2025-01-01T00:00:00Z", "active": true, "unit_price": 1.23,
	}, nil)
	require.Equal(t, 201, res.Code)
	var pr models.Pricing
	MustJSON(t, res.Body, &pr)

	// collection
	res = Do(t, r, http.MethodPost, "/api/collections", map[string]any{
		"service_agreement_id": sa.ID, "datetime": "2025-03-05T14:00:00Z", "quantity": 120, "unit": "kg", "status": "ok",
	}, nil)
	require.Equal(t, 201, res.Code)
	var coll models.Collection
	MustJSON(t, res.Body, &coll)

	// transaction
	res = Do(t, r, http.MethodPost, "/api/transactions", map[string]any{
		"service_agreement_id": sa.ID, "collection_id": coll.ID, "pricing_id": pr.ID,
		"base_qty": 120, "unit_price": 1.23, "discount_total": 0, "surcharge_total": 0, "subtotal": 147.6, "status": "created",
	}, nil)
	require.Equal(t, 201, res.Code)
	var tx models.Transaction
	MustJSON(t, res.Body, &tx)

	// order
	res = Do(t, r, http.MethodPost, "/api/orders", map[string]any{
		"client_id": cli.ID, "contract_id": ctr.ID, "billing_period": "2025-03",
		"invoice_grouping": "by_establishment", "establishment_id": est.ID,
		"total_gross": 147.6, "total_discount": 0, "total_net": 147.6, "status": "pending", "payment_status": "pending",
	}, nil)
	require.Equal(t, 201, res.Code)
	var ord models.Order
	MustJSON(t, res.Body, &ord)

	// order item
	res = Do(t, r, http.MethodPost, "/api/order_items", map[string]any{
		"order_id": ord.ID, "transaction_id": tx.ID, "description": "Linha 1", "qty": 1, "unit_price": 147.6, "discount": 0, "subtotal": 147.6,
	}, nil)
	require.Equal(t, 201, res.Code)

	return seedIDs{
		ClientID: cli.ID, EstablishmentID: est.ID, ServiceTypeID: st.ID, ServiceID: svc.ID,
		ContractID: ctr.ID, ServiceAgmtID: sa.ID, PricingModelID: pm.ID, PricingID: pr.ID,
		CollectionID: coll.ID, TransactionID: tx.ID, OrderID: ord.ID,
	}
}

// executa ciclo CRUD completo para um recurso genérico
func runCRUD(t *testing.T, r *gin.Engine, path string, create any, update any) {
	// LIST vazio/algum conteúdo
	res := Do(t, r, http.MethodGet, "/api/"+path, nil, nil)
	require.Equal(t, 200, res.Code)

	// CREATE
	res = Do(t, r, http.MethodPost, "/api/"+path, create, nil)
	require.Equal(t, 201, res.Code)
	var created map[string]any
	MustJSON(t, res.Body, &created)
	id := created["id"].(string)

	// DETAIL
	res = Do(t, r, http.MethodGet, "/api/"+path+"/"+id, nil, nil)
	require.Equal(t, 200, res.Code)

	// UPDATE
	if update != nil {
		res = Do(t, r, http.MethodPut, "/api/"+path+"/"+id, update, nil)
		require.Equal(t, 200, res.Code)
	}

	// DELETE (soft)
	res = Do(t, r, http.MethodDelete, "/api/"+path+"/"+id, nil, nil)
	require.Equal(t, 204, res.Code)

	// DETAIL not found
	res = Do(t, r, http.MethodGet, "/api/"+path+"/"+id, nil, nil)
	require.Equal(t, 404, res.Code)

	// RESTORE
	res = Do(t, r, http.MethodPost, "/api/"+path+"/"+id+"/restore", nil, nil)
	require.Equal(t, 200, res.Code)
}

// ---------- TESTE PRINCIPAL ----------

func Test_FullCRUD_AllEndpoints_SQLite(t *testing.T) {
	db := NewSQLiteMem()
	require.NoError(t, migrateAll(db))

	router := api.NewRouter(db)

	// sanity
	health := Do(t, router, http.MethodGet, "/health", nil, nil)
	require.Equal(t, 200, health.Code)

	// Seeds para FKs
	ids := seedCore(t, router, db)

	// ---- Dimensões / Apoio (simples) ----
	runCRUD(t, router, "discount_types",
		map[string]any{"code": "PAP", "Name": "Papelão"},
		map[string]any{"Name": "Papelão A+"},
	)
	runCRUD(t, router, "amount_packaging",
		map[string]any{"code": "AP-1", "Name": "Qtd 1"},
		map[string]any{"Name": "Qtd 1+"},
	)
	runCRUD(t, router, "pricing_models",
		map[string]any{"code": "UNI", "Name": "Por Unidade"},
		map[string]any{"Name": "Por Unidade+"},
	)
	runCRUD(t, router, "packaging",
		map[string]any{"code": "SACO", "Name": "Saco"},
		map[string]any{"Name": "Saco+"},
	)
	runCRUD(t, router, "material_kinds",
		map[string]any{"code": "PAP", "Name": "Papel"},
		map[string]any{"Name": "Papel+"},
	)
	runCRUD(t, router, "service_types",
		map[string]any{"code": "ADC", "Name": "Adicional"},
		map[string]any{"Name": "Adicional+"},
	)
	runCRUD(t, router, "billing_deadlines",
		map[string]any{"days_after_period_end": 30, "description": "D+30"},
		map[string]any{"description": "D+30 corr."},
	)
	runCRUD(t, router, "client_types",
		map[string]any{"code": "GER", "Name": "Gerador"},
		map[string]any{"Name": "Gerador+"},
	)
	runCRUD(t, router, "billing_compositions",
		map[string]any{"code": "COLETA", "Name": "Coleta"},
		map[string]any{"Name": "Coleta+"},
	)
	runCRUD(t, router, "address_zones",
		map[string]any{"code": "Z1", "Name": "Centro", "region": "SP"},
		map[string]any{"Name": "Centro+"},
	)

	// ---- Centrais / FKs já seedados ----
	// clients: roda CRUD em outro registro para não conflitar com seed
	runCRUD(t, router, "clients",
		map[string]any{"document": "22222222000155", "legal_name": "Cliente 2", "status": "active"},
		map[string]any{"fantasy_name": "Cli 2+"},
	)
	runCRUD(t, router, "client_contacts",
		map[string]any{"client_id": ids.ClientID, "Name": "Fulana", "email": "f@c.com", "phone": "999", "role": "FIN", "is_billing_contact": true},
		map[string]any{"phone": "888"},
	)
	runCRUD(t, router, "establishments",
		map[string]any{"client_id": ids.ClientID, "cnpj": "12345678000188", "Name": "Filial 2", "address_city": "SP", "address_state": "SP", "status": "active"},
		map[string]any{"Name": "Filial 2+"},
	)
	runCRUD(t, router, "contracts",
		map[string]any{"client_id": ids.ClientID, "start_date": "2025-02-01T00:00:00Z", "status": "active", "payment_terms": "15d", "invoice_grouping": "by_client"},
		map[string]any{"payment_terms": "20d"},
	)
	runCRUD(t, router, "services",
		map[string]any{"service_type_id": ids.ServiceTypeID, "unit_of_measure": "kg", "segment": "RSU"},
		map[string]any{"segment": "RSU+"},
	)
	runCRUD(t, router, "service_agreements",
		map[string]any{"contract_id": ids.ContractID, "service_id": ids.ServiceID, "establishment_id": ids.EstablishmentID, "active_from": "2025-02-01T00:00:00Z", "status": "active"},
		map[string]any{"status": "active"},
	)

	// ---- Calendário ----
	runCRUD(t, router, "business_calendar",
		map[string]any{"date": "2025-12-25T00:00:00Z", "region": "SP", "is_weekend": false, "is_holiday": true, "description": "Natal"},
		map[string]any{"description": "Natal BR"},
	)
	runCRUD(t, router, "billing_rules",
		map[string]any{"service_agreement_id": ids.ServiceAgmtID, "anchor_day": 10, "roll_strategy": "previous_business_day", "skip_if_zero": true},
		map[string]any{"anchor_day": 9},
	)

	// ---- Operação ----
	runCRUD(t, router, "collections",
		map[string]any{"service_agreement_id": ids.ServiceAgmtID, "datetime": time.Now().UTC().Format(time.RFC3339), "quantity": 10, "unit": "kg", "status": "ok"},
		map[string]any{"quantity": 11},
	)
	runCRUD(t, router, "weighings",
		map[string]any{"collection_id": ids.CollectionID, "gross": 120, "tare": 20, "net": 100, "ticket_number": "T-1"},
		map[string]any{"ticket_number": "T-1B"},
	)

	// ---- Pricing & Discounts ----
	runCRUD(t, router, "pricing",
		map[string]any{"service_agreement_id": ids.ServiceAgmtID, "pricing_model_id": ids.PricingModelID, "currency": "BRL", "priority": 9, "valid_from": "2025-05-01T00:00:00Z", "active": true, "unit_price": 2.34},
		map[string]any{"priority": 8},
	)
	runCRUD(t, router, "discounts",
		map[string]any{"discount_type_id": uuid.New(), "apply_by": "valor", "value": 10, "start_date": "2025-01-01T00:00:00Z", "active": true},
		map[string]any{"value": 12},
	)
	runCRUD(t, router, "discount_assignments",
		map[string]any{"transaction_id": ids.TransactionID, "discount_id": uuid.New(), "applied_value": 5},
		map[string]any{"applied_value": 6},
	)

	// ---- Transações / Billing ----
	runCRUD(t, router, "transactions",
		map[string]any{"service_agreement_id": ids.ServiceAgmtID, "pricing_id": ids.PricingID, "base_qty": 1, "unit_price": 1, "discount_total": 0, "surcharge_total": 0, "subtotal": 1, "status": "created"},
		map[string]any{"notes": "ok"},
	)
	runCRUD(t, router, "orders",
		map[string]any{"client_id": ids.ClientID, "contract_id": ids.ContractID, "billing_period": "2025-04", "invoice_grouping": "by_establishment", "total_gross": 1, "total_discount": 0, "total_net": 1, "status": "pending", "payment_status": "pending"},
		map[string]any{"status": "sent_erp"},
	)
	runCRUD(t, router, "order_items",
		map[string]any{"order_id": ids.OrderID, "transaction_id": ids.TransactionID, "description": "Linha X", "qty": 1, "unit_price": 1, "discount": 0, "subtotal": 1},
		map[string]any{"description": "Linha X+"},
	)

	// ---- Financeiro ----
	runCRUD(t, router, "receivables",
		map[string]any{"order_id": ids.OrderID, "due_date": "2025-04-10T00:00:00Z", "amount": 147.6, "status": "open", "payment_method": "boleto"},
		map[string]any{"status": "partial"},
	)
	runCRUD(t, router, "credit_notes",
		map[string]any{"order_id": ids.OrderID, "reason": "ajuste", "amount": -5, "issued_at": "2025-04-02T00:00:00Z"},
		map[string]any{"reason": "ajuste+"},
	)

	// ---- Integração & Auditoria ----
	runCRUD(t, router, "integration_events",
		map[string]any{"entity": "orders", "entity_id": ids.OrderID, "event": "publish", "status": "queued", "attempts": 0},
		map[string]any{"status": "running"},
	)
	runCRUD(t, router, "integration_mappings",
		map[string]any{"system": "omie", "local_entity": "orders", "local_id": ids.OrderID, "remote_id": "NFE123"},
		map[string]any{"remote_id": "NFE124"},
	)

	// audit_trail é gravado por middlewares no seu projeto “completo”.
	// Aqui, como o handler atual não grava Before/After automaticamente, validamos apenas list/detail sem create.
	res := Do(t, router, http.MethodGet, "/api/audit_trail", nil, nil)
	require.Equal(t, 200, res.Code)
}

func Test_UUIDInvalido_Detail(t *testing.T) {
	db := NewSQLiteMem()
	require.NoError(t, migrateAll(db))
	r := api.NewRouter(db)
	res := Do(t, r, http.MethodGet, "/api/clients/not-a-uuid", nil, nil)
	require.Equal(t, 400, res.Code)
}

func Test_Delete_Idempotente(t *testing.T) {
	db := NewSQLiteMem()
	require.NoError(t, migrateAll(db))
	r := api.NewRouter(db)
	// cria
	res := Do(t, r, http.MethodPost, "/api/clients", map[string]any{
		"document": "111", "legal_name": "X", "status": "active",
	}, nil)
	require.Equal(t, 201, res.Code)
	var created map[string]any
	MustJSON(t, res.Body, &created)
	id := created["id"].(string)

	// deleta
	res = Do(t, r, http.MethodDelete, "/api/clients/"+id, nil, nil)
	require.Equal(t, 204, res.Code)
	// deleta de novo → 404
	res = Do(t, r, http.MethodDelete, "/api/clients/"+id, nil, nil)
	require.Equal(t, 404, res.Code)
}

func Test_JsonInvalido_POST(t *testing.T) {
	db := NewSQLiteMem()
	require.NoError(t, migrateAll(db))
	r := api.NewRouter(db)
	// corpo inválido
	res := DoRaw(t, r, http.MethodPost, "/api/clients", []byte("{bad json"), nil)
	require.Equal(t, 400, res.Code)
}

func Test_PricingOverlap_Postgres(t *testing.T) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		"localhost",
		"postgres",
		"postgres",
		"musa_billing",
		"5432",
		"disable",
	)

	// 3) Abre o PG diretamente com GORM
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Errorf("não foi possível abrir Postgres com DSN do .env: %v", err)
	}

	// 4) Migra e garante a constraint EXCLUDE
	migratePricingPG(t, db)

	// 5) Router apontando pro PG
	r := api.NewRouter(db)

	// 6) Seed mínimo via API
	saID, pmID := seedCorePG(t, r)

	// 7) Primeiro pricing: deve criar
	res := Do(t, r, http.MethodPost, "/api/pricing", map[string]any{
		"service_agreement_id": saID,
		"pricing_model_id":     pmID,
		"currency":             "BRL",
		"priority":             1,
		"valid_from":           "2025-01-01T00:00:00Z",
		"valid_to":             "2025-01-31T00:00:00Z",
		"active":               true,
		"unit_price":           1.0,
	}, nil)
	require.Equal(t, 201, res.Code, "primeiro pricing deveria ser criado")

	// 8) Segundo pricing com sobreposição: deve falhar
	res = Do(t, r, http.MethodPost, "/api/pricing", map[string]any{
		"service_agreement_id": saID,
		"pricing_model_id":     pmID,
		"currency":             "BRL",
		"priority":             1,
		"valid_from":           "2025-01-15T00:00:00Z", // overlap com [01..31]
		"valid_to":             "2025-02-01T00:00:00Z",
		"active":               true,
		"unit_price":           1.0,
	}, nil)
	require.NotEqual(t, 201, res.Code, "deveria falhar por sobreposição de vigências")
}

func migratePricingPG(t *testing.T, db *gorm.DB) {
	t.Helper()

	// 1) Migrar modelos mínimos
	require.NoError(t, db.AutoMigrate(
		&models.ServiceType{}, &models.PricingModel{},
		&models.Client{}, &models.Establishment{},
		&models.Contract{}, &models.Service{}, &models.ServiceAgreement{},
		&models.Pricing{},
	))

	// 2) Extensão necessária para = em GIST (uuid, etc.)
	require.NoError(t, db.Exec(`CREATE EXTENSION IF NOT EXISTS btree_gist;`).Error)

	// 3) Descobrir o nome REAL da tabela de Pricing no GORM
	//    (ajuste conforme sua naming strategy; abaixo funciona no default pluralizado)
	tbl := db.NamingStrategy.TableName("pricings") // se você usa singular, troque para "pricing"

	// 4) Criar EXCLUDE CONSTRAINT com o range correto (tstzrange para timestamptz)
	//    e com escopo mínimo que você de fato usa no teste (SA + PricingModel),
	//    parcial para 'active = true'.
	sql := fmt.Sprintf(`
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = '%s_no_overlap'
  ) THEN
    ALTER TABLE %s
      ADD CONSTRAINT %s_no_overlap
      EXCLUDE USING gist (
        service_agreement_id WITH =,
        pricing_model_id     WITH =,
        tstzrange(valid_from, COALESCE(valid_to, 'infinity'::timestamptz), '[]') WITH &&
      )
      WHERE (active)
      DEFERRABLE INITIALLY IMMEDIATE;
  END IF;
END$$;`, tbl, tbl, tbl)

	require.NoError(t, db.Exec(sql).Error)
}

// cria o mínimo via API e retorna (serviceAgreementID, pricingModelID)
func seedCorePG(t *testing.T, r *gin.Engine) (string, string) {
	// service_type
	res := Do(t, r, http.MethodPost, "/api/service_types", map[string]any{
		"code": "REC", "Name": "Recorrente",
	}, nil)
	require.Equal(t, 201, res.Code)
	var st map[string]any
	MustJSON(t, res.Body, &st)

	// pricing_model
	res = Do(t, r, http.MethodPost, "/api/pricing_models", map[string]any{
		"code": "UNIT", "Name": "Unidade",
	}, nil)
	require.Equal(t, 201, res.Code)
	var pm map[string]any
	MustJSON(t, res.Body, &pm)

	// client
	res = Do(t, r, http.MethodPost, "/api/clients", map[string]any{
		"document": "111", "legal_name": "Cliente PG", "status": "active",
	}, nil)
	require.Equal(t, 201, res.Code)
	var cl map[string]any
	MustJSON(t, res.Body, &cl)

	// establishment
	res = Do(t, r, http.MethodPost, "/api/establishments", map[string]any{
		"client_id": cl["id"], "cnpj": "22222222000100", "Name": "Filial",
		"address_city": "SP", "address_state": "SP", "status": "active",
	}, nil)
	require.Equal(t, 201, res.Code)
	var est map[string]any
	MustJSON(t, res.Body, &est)

	// contract
	res = Do(t, r, http.MethodPost, "/api/contracts", map[string]any{
		"client_id": cl["id"], "status": "active", "payment_terms": "30D",
		"invoice_grouping": "by_agreement",
		"start_date":       "2025-01-01T00:00:00Z",
	}, nil)
	require.Equal(t, 201, res.Code)
	var ct map[string]any
	MustJSON(t, res.Body, &ct)

	// service
	res = Do(t, r, http.MethodPost, "/api/services", map[string]any{
		"service_type_id": st["id"], "unit_of_measure": "unidade",
		"default_pricing_model_id": pm["id"],
		"segment":                  "geral",
	}, nil)
	require.Equal(t, 201, res.Code)
	var sv map[string]any
	MustJSON(t, res.Body, &sv)

	// service_agreement
	res = Do(t, r, http.MethodPost, "/api/service_agreements", map[string]any{
		"contract_id": ct["id"], "service_id": sv["id"], "establishment_id": est["id"],
		"active_from": "2025-01-01T00:00:00Z", "status": "active",
	}, nil)
	require.Equal(t, 201, res.Code)
	var sa map[string]any
	MustJSON(t, res.Body, &sa)

	return sa["id"].(string), pm["id"].(string)
}
