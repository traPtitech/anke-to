package model

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// 複数回答を禁止するアンケートだけ、回答登録時にこの行を排他ロックする。
type respondentCreationLock struct {
	QuestionnaireID int `gorm:"type:int(11);primaryKey;autoIncrement:false"`
}

func migrationRespondentCreationLocks() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "3.6_respondent_creation_locks",
		Migrate: func(tx *gorm.DB) error {
			return tx.Migrator().CreateTable(&respondentCreationLock{})
		},
	}
}
