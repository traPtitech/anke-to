package model

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func migrationMetricsIndexes() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "3.2_metrics_indexes",
		Migrate: func(tx *gorm.DB) error {
			type indexTarget struct {
				model     any
				indexName string
			}
			indexes := []indexTarget{
				{&Questionnaires{}, "idx_questionnaires_deleted_at"},
				{&Questions{}, "idx_question_metrics"},
				{&Respondents{}, "idx_respondents_deleted_at"},
				{&Respondents{}, "idx_respondents_user_deleted_qid"},
				{&Respondents{}, "idx_respondents_qid_user_deleted_submitted"},
				{&Responses{}, "idx_responses_deleted_at"},
				{&Administrators{}, "idx_administrators_user_traqid"},
				{&Targets{}, "idx_targets_user_traqid"},
			}
			for _, idx := range indexes {
				if tx.Migrator().HasIndex(idx.model, idx.indexName) {
					continue
				}
				if err := tx.Migrator().CreateIndex(idx.model, idx.indexName); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
