package store

import (
	"database/sql"
	"fmt"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ensureAndMigratePostgres assure the DB does exist;
// if it doesn't, connects in the DB, creates it, open the path;
// runs AutoMigrate and constraints.
func ensureAndMigratePostgres(dsn string, migrate func(*gorm.DB) error, applyConstraints func(*gorm.DB)) error {
	parts := parseDSNMap(dsn)
	dbname := parts["dbname"]
	if dbname == "" {
		return fmt.Errorf("DATABASE_URL sem 'dbname='")
	}

	// 1) Connection
	admin := parts
	admin["dbname"] = "postgres"
	adminDSN := joinDSN(admin)

	adminSQL, err := sql.Open("postgres", adminDSN)
	if err != nil {
		return fmt.Errorf("abrindo admin db: %w", err)
	}
	defer adminSQL.Close()

	var exists int
	if err := adminSQL.QueryRow(`SELECT 1 FROM pg_database WHERE datname=$1`, dbname).Scan(&exists); err != nil {
		// not found -> creates DB
		if err == sql.ErrNoRows || strings.Contains(strings.ToLower(err.Error()), "no rows") {
			_, err2 := adminSQL.Exec(`CREATE DATABASE ` + quoteIdent(dbname) + ` WITH ENCODING 'UTF8' TEMPLATE template0`)
			if err2 != nil {
				return fmt.Errorf("criando database %s: %w", dbname, err2)
			}
		} else {
			// if any drivers return other errors, we still try it.
			_, err2 := adminSQL.Exec(`CREATE DATABASE ` + quoteIdent(dbname) + ` WITH ENCODING 'UTF8' TEMPLATE template0`)
			if err2 != nil && !strings.Contains(err2.Error(), "already exists") {
				return fmt.Errorf("criando database %s: %w", dbname, err2)
			}
		}
	}

	// 2) opens DB
	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("abrindo destino: %w", err)
	}

	// 2.1) necessary extensions
	if err := gdb.Exec(`CREATE EXTENSION IF NOT EXISTS btree_gist;`).Error; err != nil {
		return fmt.Errorf("btree_gist: %w", err)
	}

	// 3) migrate
	if err := migrate(gdb); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// 4) constraints (CHECK, FKs, EXCLUDE)
	applyConstraints(gdb)

	// 5) ok
	db = gdb
	return nil
}

// applyDBConstraints adds Checks, FKs and the EXCLUSION constraint for pricing validity.
// Requires PostgreSQL (uses daterange + btree_gist).
func applyDBConstraints(db *gorm.DB) {
	// Extensions (idempotent)
	_ = db.Exec(`CREATE EXTENSION IF NOT EXISTS btree_gist;`).Error

	// ---- Domain CHECK constraints (idempotent) ----
	checks := []string{
		`ALTER TABLE orders
		   ADD CONSTRAINT IF NOT EXISTS orders_status_chk
		   CHECK (status IN ('pending','sent_erp','invoiced','paid','canceled','error'));`,

		`ALTER TABLE orders
		   ADD CONSTRAINT IF NOT EXISTS orders_paystatus_chk
		   CHECK (payment_status IN ('pending','partial','paid','overdue'));`,

		`ALTER TABLE transactions
		   ADD CONSTRAINT IF NOT EXISTS transactions_status_chk
		   CHECK (status IN ('created','adjusted','canceled'));`,

		`ALTER TABLE collections
		   ADD CONSTRAINT IF NOT EXISTS collections_status_chk
		   CHECK (status IN ('ok','canceled','pending_review'));`,

		`ALTER TABLE contracts
		   ADD CONSTRAINT IF NOT EXISTS contracts_status_chk
		   CHECK (status IN ('active','suspended','closed'));`,

		`ALTER TABLE discounts
		   ADD CONSTRAINT IF NOT EXISTS discounts_apply_by_chk
		   CHECK (apply_by IN ('percentual','valor'));`,
	}
	for _, s := range checks {
		_ = db.Exec(s).Error
	}

	// ---- Foreign Keys (idempotent) ----
	fks := []string{
		`ALTER TABLE service_agreements
		   ADD CONSTRAINT IF NOT EXISTS fk_sa_contract
		     FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE RESTRICT,
		   ADD CONSTRAINT IF NOT EXISTS fk_sa_service
		     FOREIGN KEY (service_id)  REFERENCES services(id)  ON DELETE RESTRICT,
		   ADD CONSTRAINT IF NOT EXISTS fk_sa_estab
		     FOREIGN KEY (establishment_id) REFERENCES establishments(id) ON DELETE RESTRICT;`,

		`ALTER TABLE transactions
		   ADD CONSTRAINT IF NOT EXISTS fk_tx_sa
		     FOREIGN KEY (service_agreement_id) REFERENCES service_agreements(id) ON DELETE RESTRICT,
		   ADD CONSTRAINT IF NOT EXISTS fk_tx_prc
		     FOREIGN KEY (pricing_id) REFERENCES pricing(id) ON DELETE RESTRICT;`,

		`ALTER TABLE order_items
		   ADD CONSTRAINT IF NOT EXISTS fk_oi_order
		     FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT,
		   ADD CONSTRAINT IF NOT EXISTS fk_oi_tx
		     FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE RESTRICT;`,

		`ALTER TABLE orders
		   ADD CONSTRAINT IF NOT EXISTS fk_order_client
		     FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE RESTRICT,
		   ADD CONSTRAINT IF NOT EXISTS fk_order_contract
		     FOREIGN KEY (contract_id) REFERENCES contracts(id) ON DELETE RESTRICT;`,

		`ALTER TABLE receivables
		   ADD CONSTRAINT IF NOT EXISTS fk_rcv_order
		     FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT;`,
	}
	for _, s := range fks {
		_ = db.Exec(s).Error
	}

	// ---- EXCLUSION constraint: prevent overlapping pricing validity for same scope (idempotent) ----
	_ = db.Exec(`
	DO $$
	BEGIN
	  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'pricing_no_overlap') THEN
	    ALTER TABLE pricing
	      ADD CONSTRAINT pricing_no_overlap
	      EXCLUDE USING gist (
	        COALESCE(service_id,           '00000000-0000-0000-0000-000000000000'::uuid) WITH =,
	        COALESCE(service_agreement_id, '00000000-0000-0000-0000-000000000000'::uuid) WITH =,
	        COALESCE(client_id,            '00000000-0000-0000-0000-000000000000'::uuid) WITH =,
	        COALESCE(establishment_id,     '00000000-0000-0000-0000-000000000000'::uuid) WITH =,
	        COALESCE(material_kind_id,     '00000000-0000-0000-0000-000000000000'::uuid) WITH =,
	        COALESCE(packaging_type_id,    '00000000-0000-0000-0000-000000000000'::uuid) WITH =,
	        pricing_model_id WITH =,
	        daterange(valid_from, COALESCE(valid_to, 'infinity'::timestamp)) WITH &&
	      );
	  END IF;
	END$$;
	`).Error
}

func parseDSNMap(dsn string) map[string]string {
	parts := map[string]string{}
	for _, kv := range strings.Fields(dsn) {
		if i := strings.IndexByte(kv, '='); i > 0 {
			k := strings.TrimSpace(kv[:i])
			v := strings.TrimSpace(kv[i+1:])
			parts[k] = v
		}
	}
	return parts
}
func joinDSN(m map[string]string) string {
	var b []string
	for k, v := range m {
		b = append(b, fmt.Sprintf("%s=%s", k, v))
	}
	return strings.Join(b, " ")
}
func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
