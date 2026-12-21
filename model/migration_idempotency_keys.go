package model

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func migrationIdempotencyKeys() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "3.4_idempotency_keys",
		Migrate: func(tx *gorm.DB) error {
			return tx.Migrator().CreateTable(&IdempotencyKeys{})
		},
	}
}
