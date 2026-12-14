package model

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// mysqlErrDuplicateEntry MySQL/MariaDB の一意制約違反のエラー番号
const mysqlErrDuplicateEntry = 1062

// IdempotencyKeyTTL 冪等キーの有効期間。過ぎたキーは未使用として扱い、定期的に削除する。
// 再送 (失敗後のリトライ) を受け止めるには十分長く、記録が際限なく増えない長さにしている
const IdempotencyKeyTTL = 24 * time.Hour

// idempotencyKeyCutoff これより前に作られたキーは期限切れ
func idempotencyKeyCutoff() time.Time {
	return time.Now().Add(-IdempotencyKeyTTL)
}

// ErrDuplicatedIdempotencyKey 同じユーザー・操作・キーの組がすでに記録されている
var ErrDuplicatedIdempotencyKey = errors.New("idempotency key is already used")

// IdempotencyKeys 作成系リクエストの冪等キー。作成したリソースと同じトランザクションで記録し、
// 「リソースだけある」「キーだけある」状態を作らない。
type IdempotencyKeys struct {
	ID int `gorm:"type:int(11);not null;primaryKey;autoIncrement"`
	// UserTraqid + Scope + Key が一意。同時に同じキーで作成しようとした2件目は、
	// 1件目のコミットまで挿入を待たされた後に一意制約違反になる。
	UserTraqid     string `gorm:"type:varchar(32);size:32;not null;uniqueIndex:idx_idempotency_keys_user_scope_key,priority:1"`
	Scope          string `gorm:"type:varchar(64);size:64;not null;uniqueIndex:idx_idempotency_keys_user_scope_key,priority:2"`
	IdempotencyKey string `gorm:"type:varchar(64);size:64;not null;uniqueIndex:idx_idempotency_keys_user_scope_key,priority:3"`
	// RequestHash 同じキーで別内容のリクエストが送られたことを検出するためのリクエスト本体のハッシュ
	RequestHash string `gorm:"type:char(64);size:64;not null"`
	// ResourceID 作成したリソース (アンケートID・回答ID) 。作成前に行を確保するため 0 で挿入し、同じトランザクション内で設定する
	ResourceID int       `gorm:"type:int(11);not null;default:0"`
	CreatedAt  time.Time `gorm:"type:DATETIME(6);not null;index:idx_idempotency_keys_created_at"`
}

// IdempotencyKey IdempotencyKeys のリポジトリ
type IdempotencyKey struct{}

func NewIdempotencyKey() *IdempotencyKey {
	return new(IdempotencyKey)
}

// InsertIdempotencyKey キーを記録し、行IDを返す。同じ組が有効期間内にあれば ErrDuplicatedIdempotencyKey を返す。
// 期限切れの同じ組は削除してから記録し直す
func (*IdempotencyKey) InsertIdempotencyKey(ctx context.Context, userID string, scope string, key string, requestHash string) (int, error) {
	db, err := getTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get transaction: %w", err)
	}

	// 範囲条件の DELETE はギャップロックを取り、同時に作成する別のトランザクションの INSERT とデッドロックする。
	// ロックを取らない読み取りで期限切れの行を探し、あるときだけその行を主キーで削除する
	var expiredIDs []int
	err = db.
		Model(&IdempotencyKeys{}).
		Where("user_traqid = ? AND scope = ? AND idempotency_key = ? AND created_at < ?", userID, scope, key, idempotencyKeyCutoff()).
		Pluck("id", &expiredIDs).Error
	if err != nil {
		return 0, fmt.Errorf("failed to find expired idempotency key: %w", err)
	}
	if len(expiredIDs) > 0 {
		if err := db.Delete(&IdempotencyKeys{}, expiredIDs).Error; err != nil {
			return 0, fmt.Errorf("failed to delete expired idempotency key: %w", err)
		}
	}

	row := IdempotencyKeys{
		UserTraqid:     userID,
		Scope:          scope,
		IdempotencyKey: key,
		RequestHash:    requestHash,
		CreatedAt:      time.Now(),
	}
	err = db.Create(&row).Error
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlErrDuplicateEntry {
			return 0, ErrDuplicatedIdempotencyKey
		}
		return 0, fmt.Errorf("failed to insert idempotency key: %w", err)
	}

	return row.ID, nil
}

// SetIdempotencyKeyResource InsertIdempotencyKey で確保した行に作成したリソースのIDを記録する
func (*IdempotencyKey) SetIdempotencyKeyResource(ctx context.Context, id int, resourceID int) error {
	db, err := getTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get transaction: %w", err)
	}

	result := db.
		Model(&IdempotencyKeys{}).
		Where("id = ?", id).
		Update("resource_id", resourceID)
	if result.Error != nil {
		return fmt.Errorf("failed to set idempotency key resource: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNoRecordUpdated
	}

	return nil
}

// GetIdempotencyKey 有効期間内の記録済みのキーを取得する。なければ ErrRecordNotFound を返す
func (*IdempotencyKey) GetIdempotencyKey(ctx context.Context, userID string, scope string, key string) (*IdempotencyKeys, error) {
	db, err := getTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	row := IdempotencyKeys{}
	err = db.
		Where("user_traqid = ? AND scope = ? AND idempotency_key = ? AND created_at >= ?", userID, scope, key, idempotencyKeyCutoff()).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get idempotency key: %w", err)
	}

	return &row, nil
}

// DeleteExpiredIdempotencyKeys 期限切れのキーを削除し、削除した件数を返す
func (*IdempotencyKey) DeleteExpiredIdempotencyKeys(ctx context.Context) (int64, error) {
	db, err := getTx(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get transaction: %w", err)
	}

	result := db.Where("created_at < ?", idempotencyKeyCutoff()).Delete(&IdempotencyKeys{})
	if result.Error != nil {
		return 0, fmt.Errorf("failed to delete expired idempotency keys: %w", result.Error)
	}

	return result.RowsAffected, nil
}

// RunIdempotencyKeyCleanup ctx が終わるまで interval ごとに期限切れのキーを削除する。
// 削除の失敗は onError に渡して次の回に再試行する
func RunIdempotencyKeyCleanup(ctx context.Context, interval time.Duration, onError func(error)) {
	repo := NewIdempotencyKey()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := repo.DeleteExpiredIdempotencyKeys(ctx); err != nil {
				onError(err)
			}
		}
	}
}
