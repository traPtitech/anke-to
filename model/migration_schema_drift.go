package model

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// migrationSchemaDrift 過去のモデル定義の誤りで生じた列定義のずれを、現在のモデル定義に揃える。
//   - responses.modified_at: タグの綴り誤りで既定値 CURRENT_TIMESTAMP が付いていなかった
//   - administrator_groups.group_id: v3 以降の新規作成では varchar(36) になっていた
//
// どちらも MODIFY COLUMN で現在の定義を当てるだけなので、既に揃っている DB に対しても安全に実行できる。
func migrationSchemaDrift() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "3.3_schema_drift",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Migrator().AlterColumn(&Responses{}, "ModifiedAt"); err != nil {
				return err
			}
			return tx.Migrator().AlterColumn(&AdministratorGroups{}, "GroupID")
		},
	}
}
