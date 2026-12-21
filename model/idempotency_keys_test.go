package model

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdempotencyKey(t *testing.T) {
	t.Parallel()
	repo := NewIdempotencyKey()
	ctx := context.Background()

	t.Run("a reserved key is found with the resource recorded later", func(t *testing.T) {
		t.Parallel()
		key := uuid.NewString()
		id, err := repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "hash")
		require.NoError(t, err)

		reserved, err := repo.GetIdempotencyKey(ctx, userOne, "scope", key)
		require.NoError(t, err)
		assert.Equal(t, "hash", reserved.RequestHash)
		assert.Zero(t, reserved.ResourceID)

		require.NoError(t, repo.SetIdempotencyKeyResource(ctx, id, 42))
		completed, err := repo.GetIdempotencyKey(ctx, userOne, "scope", key)
		require.NoError(t, err)
		assert.Equal(t, 42, completed.ResourceID)
	})

	t.Run("the same user, scope and key cannot be reserved twice", func(t *testing.T) {
		t.Parallel()
		key := uuid.NewString()
		_, err := repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "hash")
		require.NoError(t, err)

		_, err = repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "other hash")

		assert.ErrorIs(t, err, ErrDuplicatedIdempotencyKey)
	})

	t.Run("the key is independent per user and per scope", func(t *testing.T) {
		t.Parallel()
		key := uuid.NewString()
		_, err := repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "hash")
		require.NoError(t, err)

		_, err = repo.InsertIdempotencyKey(ctx, userTwo, "scope", key, "hash")
		assert.NoError(t, err)
		_, err = repo.InsertIdempotencyKey(ctx, userOne, "other scope", key, "hash")
		assert.NoError(t, err)
	})

	t.Run("a key rolled back with its transaction can be reserved again", func(t *testing.T) {
		t.Parallel()
		key := uuid.NewString()
		err := NewTransaction().Do(ctx, nil, func(ctx context.Context) error {
			if _, err := repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "hash"); err != nil {
				return err
			}
			return errInjected
		})
		require.ErrorIs(t, err, errInjected)

		_, err = repo.GetIdempotencyKey(ctx, userOne, "scope", key)
		assert.ErrorIs(t, err, ErrRecordNotFound)
		_, err = repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "hash")
		assert.NoError(t, err)
	})

	t.Run("recording a resource for an unknown reservation fails", func(t *testing.T) {
		t.Parallel()
		assert.ErrorIs(t, repo.SetIdempotencyKeyResource(ctx, -1, 42), ErrNoRecordUpdated)
	})

	t.Run("an expired key is treated as unused and can be reserved again", func(t *testing.T) {
		t.Parallel()
		key := uuid.NewString()
		id, err := repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "old hash")
		require.NoError(t, err)
		require.NoError(t, repo.SetIdempotencyKeyResource(ctx, id, 42))
		ageIdempotencyKey(t, id, IdempotencyKeyTTL+time.Minute)

		_, err = repo.GetIdempotencyKey(ctx, userOne, "scope", key)
		require.ErrorIs(t, err, ErrRecordNotFound, "an expired key must not return the old resource")

		_, err = repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "new hash")
		require.NoError(t, err)
		reserved, err := repo.GetIdempotencyKey(ctx, userOne, "scope", key)
		require.NoError(t, err)
		assert.Equal(t, "new hash", reserved.RequestHash)
		assert.Zero(t, reserved.ResourceID)
	})

	t.Run("a key just before expiry is still in effect", func(t *testing.T) {
		t.Parallel()
		key := uuid.NewString()
		id, err := repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "hash")
		require.NoError(t, err)
		ageIdempotencyKey(t, id, IdempotencyKeyTTL-time.Minute)

		_, err = repo.GetIdempotencyKey(ctx, userOne, "scope", key)
		require.NoError(t, err)
		_, err = repo.InsertIdempotencyKey(ctx, userOne, "scope", key, "hash")
		assert.ErrorIs(t, err, ErrDuplicatedIdempotencyKey)
	})
}

func TestDeleteExpiredIdempotencyKeys(t *testing.T) {
	// 期限切れの行を全件削除するため、他のテストと並行させない
	repo := NewIdempotencyKey()
	ctx := context.Background()
	expiredID, err := repo.InsertIdempotencyKey(ctx, userOne, "purge", uuid.NewString(), "hash")
	require.NoError(t, err)
	ageIdempotencyKey(t, expiredID, IdempotencyKeyTTL+time.Minute)
	liveKey := uuid.NewString()
	liveID, err := repo.InsertIdempotencyKey(ctx, userOne, "purge", liveKey, "hash")
	require.NoError(t, err)
	ageIdempotencyKey(t, liveID, IdempotencyKeyTTL-time.Minute)

	deleted, err := repo.DeleteExpiredIdempotencyKeys(ctx)
	require.NoError(t, err)

	assert.GreaterOrEqual(t, deleted, int64(1))
	var remaining []int
	require.NoError(t, db.Model(&IdempotencyKeys{}).Where("id IN ?", []int{expiredID, liveID}).Pluck("id", &remaining).Error)
	assert.Equal(t, []int{liveID}, remaining)
}

func TestIdempotencyKeyCleanupRunsPeriodicallyUntilCanceled(t *testing.T) {
	repo := NewIdempotencyKey()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	expiredID, err := repo.InsertIdempotencyKey(ctx, userTwo, "cleanup", uuid.NewString(), "hash")
	require.NoError(t, err)
	ageIdempotencyKey(t, expiredID, IdempotencyKeyTTL+time.Minute)

	done := make(chan struct{})
	go func() {
		defer close(done)
		RunIdempotencyKeyCleanup(ctx, 10*time.Millisecond, func(error) {})
	}()

	require.Eventually(t, func() bool {
		var count int64
		require.NoError(t, db.Model(&IdempotencyKeys{}).Where("id = ?", expiredID).Count(&count).Error)
		return count == 0
	}, 5*time.Second, 10*time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cleanup did not stop after the context was canceled")
	}
}

func TestIdempotencyKeyCleanupReportsErrorsAndKeepsRunning(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// 不正なトランザクションを入れた ctx で、毎回の削除を失敗させる
	failing := context.WithValue(ctx, txKey, "not a transaction")
	errs := make(chan error, 2)

	go RunIdempotencyKeyCleanup(failing, time.Millisecond, func(err error) {
		select {
		case errs <- err:
		default:
		}
	})

	for range 2 {
		select {
		case err := <-errs:
			assert.ErrorIs(t, err, ErrInvalidTx)
		case <-time.After(5 * time.Second):
			t.Fatal("cleanup stopped reporting after a failure")
		}
	}
}

// ageIdempotencyKey キーの作成日時を age だけ過去にずらす
func ageIdempotencyKey(t *testing.T, id int, age time.Duration) {
	t.Helper()
	require.NoError(t, db.Model(&IdempotencyKeys{}).Where("id = ?", id).Update("created_at", time.Now().Add(-age)).Error)
}
