package test

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// NewSQLiteMem cria um banco SQLite em memória para testes.
// Ativa FKs (PRAGMA) e retorna *gorm.DB pronto para AutoMigrate.
func NewSQLiteMem() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		log.Fatalf("sqlite open: %v", err)
	}
	// Ativa validação de chaves estrangeiras no SQLite
	db.Exec("PRAGMA foreign_keys = ON;")
	return db
}

// NewPostgresFromEnv (opcional) — abre Postgres com DSN de TEST_PG_DSN.
// Retorna (db, true) se conseguiu abrir, ou (nil, false) caso contrário.
func NewPostgresFromEnv() (*gorm.DB, bool) {
	dsn := os.Getenv("TEST_PG_DSN")
	if dsn == "" {
		return nil, false
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Printf("open pg: %v", err)
		return nil, false
	}
	return db, true
}

// ResourceRegistrar é útil se você quiser injetar rotas extras em testes.
type ResourceRegistrar func(r *gin.Engine, db *gorm.DB)
