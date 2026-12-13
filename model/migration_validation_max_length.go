package model

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func migrationValidationMaxLength() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "3.2_validation_max_length",
		Migrate: func(tx *gorm.DB) error {
			if !tx.Migrator().HasColumn(&Validations{}, "max_length") {
				if err := tx.Migrator().AddColumn(&Validations{}, "max_length"); err != nil {
					return err
				}
			}

			return backfillValidationMaxLength(tx)
		},
	}
}

func backfillValidationMaxLength(tx *gorm.DB) error {
	return tx.Exec(`
		UPDATE validations
		SET max_length = CAST(SUBSTRING(regex_pattern, 6, CHAR_LENGTH(regex_pattern) - 7) AS UNSIGNED)
		WHERE max_length IS NULL
			AND regex_pattern REGEXP '^\\^\\.\\{0,[0-9]+\\}\\$$'
			AND CHAR_LENGTH(regex_pattern) <= 25
			AND CAST(SUBSTRING(regex_pattern, 6, CHAR_LENGTH(regex_pattern) - 7) AS UNSIGNED) BETWEEN 1 AND 2147483647
	`).Error
}
