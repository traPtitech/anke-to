package model

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func migrationMemberCollations() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "3.5_member_collations",
		Migrate: func(tx *gorm.DB) error {
			// ALTER TABLE は暗黙にコミットされるため、全表の複合主キーを先に検査する。
			type memberKey struct{ table, column string }
			tables := []memberKey{
				{"target_users", "user_traqid"},
				{"target_groups", "group_id"},
				{"administrator_groups", "group_id"},
				{"administrator_users", "user_traqid"},
				{"administrators", "user_traqid"},
				{"respondents", "user_traqid"},
				// 未回答者の判定で respondents.user_traqid と比較する。
				{"targets", "user_traqid"},
			}
			var pending []memberKey
			for _, key := range tables {
				var collation string
				err := tx.Raw(`SELECT COLLATION_NAME FROM information_schema.COLUMNS
					WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`, key.table, key.column).Row().Scan(&collation)
				if err != nil {
					return fmt.Errorf("read %s collation: %w", key.table, err)
				}
				if collation == "utf8mb4_unicode_ci" {
					continue
				}
				pending = append(pending, key)
				// 回答者は同じアンケートに複数回回答でき、ユーザーIDに一意制約はない。
				if key.table == "respondents" {
					continue
				}
				var conflict bool
				query := fmt.Sprintf(`SELECT EXISTS (
					SELECT 1 FROM %s GROUP BY questionnaire_id, CONVERT(%s USING utf8mb4) COLLATE utf8mb4_unicode_ci
					HAVING COUNT(*) > 1
				)`, key.table, key.column)
				if err := tx.Raw(query).Scan(&conflict).Error; err != nil {
					return fmt.Errorf("check %s collation: %w", key.table, err)
				}
				if conflict {
					return fmt.Errorf("primary key collision in %s under utf8mb4_unicode_ci", key.table)
				}
			}
			for _, key := range pending {
				if err := tx.Exec("ALTER TABLE " + key.table + " CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci").Error; err != nil {
					return fmt.Errorf("convert %s collation: %w", key.table, err)
				}
			}
			return nil
		},
	}
}
