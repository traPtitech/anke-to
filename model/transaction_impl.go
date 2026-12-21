package model

import (
	"context"
	"database/sql"

	"gorm.io/gorm"
)

type ctxKey string

const (
	txKey ctxKey = "transaction"
)

// Transaction ITransactionの実装
type Transaction struct{}

func NewTransaction() *Transaction {
	return &Transaction{}
}

// Do トランザクション用の関数
func (*Transaction) Do(ctx context.Context, txOption *sql.TxOptions, f func(ctx context.Context) error) error {
	fc := func(tx *gorm.DB) error {
		ctx = context.WithValue(ctx, txKey, tx)

		err := f(ctx)
		if err != nil {
			return err
		}

		return nil
	}

	// 接続プールが埋まっているときに、リクエストが打ち切られても空き接続を待ち続けないよう ctx を渡す
	conn := db.WithContext(ctx)
	if txOption == nil {
		err := conn.Transaction(fc)
		if err != nil {
			// fmt.Errorfで包むとecho.HTTPError型周りが面倒なので、そのまま返す
			return err
		}
	} else {
		err := conn.Transaction(fc, txOption)
		if err != nil {
			// fmt.Errorfで包むとecho.HTTPError型周りが面倒なので、そのまま返す
			return err
		}
	}

	return nil
}

func getTx(ctx context.Context) (*gorm.DB, error) {
	iDB := ctx.Value(txKey)
	if iDB == nil {
		return db.Session(&gorm.Session{
			Context: ctx,
		}), nil
	}

	db, ok := iDB.(*gorm.DB)
	if !ok {
		return nil, ErrInvalidTx
	}

	return db.Session(&gorm.Session{
		Context: ctx,
	}), nil
}

func hasActiveTx(ctx context.Context) bool {
	return ctx.Value(txKey) != nil
}
