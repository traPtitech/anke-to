package model

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migrations is all db migrations
func Migrations() []*gormigrate.Migration {
	return []*gormigrate.Migration{
		v3(),
		v3_1(),
		migrationValidationMaxLength(),
		migrationMetricsIndexes(),
		migrationSchemaDrift(),
		migrationIdempotencyKeys(),
		migrationMemberCollations(),
		{
			ID: "3.6_response_revision",
			Migrate: func(tx *gorm.DB) error {
				return tx.Migrator().AddColumn(&Respondents{}, "Revision")
			},
		},
	}
}

func AllTables() []interface{} {
	return []interface{}{
		&Questionnaires{},
		&Questions{},
		&Respondents{},
		&Responses{},
		&Administrators{},
		&AdministratorUsers{},
		&AdministratorGroups{},
		&Options{},
		&ScaleLabels{},
		&Targets{},
		&TargetUsers{},
		&TargetGroups{},
		&ReminderTargets{},
		&Validations{},
		&IdempotencyKeys{},
	}
}
