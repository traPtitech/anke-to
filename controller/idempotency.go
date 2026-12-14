package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/labstack/echo/v4"
	"github.com/traPtitech/anke-to/model"
)

// Idempotency-Key の対象となる操作。同じキーでも操作が違えば別のキーとして扱う
const (
	idempotencyScopePostQuestionnaire         = "POST /questionnaires"
	idempotencyScopePostQuestionnaireResponse = "POST /questionnaires/{questionnaireID}/responses"
)

// idempotencyKeyPattern OpenAPI の idempotencyKeyInHeader と同じ制約
var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// idempotencyKeyRepository is the subset of model.IdempotencyKey the controller
// uses; it is injected so that failure paths can be tested.
type idempotencyKeyRepository interface {
	InsertIdempotencyKey(ctx context.Context, userID string, scope string, key string, requestHash string) (int, error)
	SetIdempotencyKeyResource(ctx context.Context, id int, resourceID int) error
	GetIdempotencyKey(ctx context.Context, userID string, scope string, key string) (*model.IdempotencyKeys, error)
}

// idempotentCreation は Idempotency-Key 付きの作成リクエスト1件を表す。
// nil は Idempotency-Key なし (毎回作成する従来の動作) を表し、各メソッドは何もしない。
type idempotentCreation struct {
	repo        idempotencyKeyRepository
	userID      string
	scope       string
	key         string
	requestHash string
	rowID       int
}

// newIdempotentCreation key が空なら nil を返す。key の形式が不正なら 400 を返す。
// request は同じキーでの再送が同じ内容かを判定するために JSON にしてハッシュを取る。
func newIdempotentCreation(repo idempotencyKeyRepository, userID string, scope string, key string, request any) (*idempotentCreation, error) {
	if key == "" {
		return nil, nil
	}
	if !idempotencyKeyPattern.MatchString(key) {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid Idempotency-Key: must be 1-64 characters of A-Z, a-z, 0-9, '_' or '-'")
	}
	// request は API のリクエスト型 (JSON から Bind した値) なので Marshal は失敗しない
	body, _ := json.Marshal(request)
	sum := sha256.Sum256(body)
	return &idempotentCreation{
		repo:        repo,
		userID:      userID,
		scope:       scope,
		key:         key,
		requestHash: hex.EncodeToString(sum[:]),
	}, nil
}

// run は同じキーで作成済みならそのリソースIDを返し、未使用なら create で作成する。
// create は reserve と complete をリソースの作成と同じトランザクション内で呼ぶこと。
// 作成済みのときは create を呼ばないので、通知などの副作用も繰り返さない。
func (ic *idempotentCreation) run(ctx context.Context, create func() (int, error)) (int, error) {
	if resourceID, found, err := ic.lookup(ctx); err != nil || found {
		return resourceID, err
	}

	resourceID, err := create()
	if errors.Is(err, model.ErrDuplicatedIdempotencyKey) {
		// 同じキーの並行リクエストが先にコミットした。一意制約違反はコミット後にしか起きないため、記録は必ず読める
		resourceID, _, err = ic.lookup(ctx)
	}
	return resourceID, err
}

func (ic *idempotentCreation) lookup(ctx context.Context) (resourceID int, found bool, err error) {
	if ic == nil {
		return 0, false, nil
	}

	row, err := ic.repo.GetIdempotencyKey(ctx, ic.userID, ic.scope, ic.key)
	if errors.Is(err, model.ErrRecordNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, echo.NewHTTPError(http.StatusInternalServerError, fmt.Errorf("failed to get idempotency key: %w", err))
	}
	if row.RequestHash != ic.requestHash {
		return 0, false, echo.NewHTTPError(http.StatusUnprocessableEntity, "Idempotency-Key is already used for a different request")
	}
	return row.ResourceID, true, nil
}

// reserve はトランザクションの最初にキーを記録する。同じキーの並行リクエストは
// ここで先行トランザクションの終了まで待ち、先行がコミットすれば ErrDuplicatedIdempotencyKey になる。
func (ic *idempotentCreation) reserve(ctx context.Context) error {
	if ic == nil {
		return nil
	}

	id, err := ic.repo.InsertIdempotencyKey(ctx, ic.userID, ic.scope, ic.key, ic.requestHash)
	if err != nil {
		return err
	}
	ic.rowID = id
	return nil
}

// complete は作成したリソースのIDをキーに記録する
func (ic *idempotentCreation) complete(ctx context.Context, resourceID int) error {
	if ic == nil {
		return nil
	}

	return ic.repo.SetIdempotencyKeyResource(ctx, ic.rowID, resourceID)
}
