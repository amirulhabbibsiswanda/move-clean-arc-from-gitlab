package repositroy

import (
	"context"
	"database/sql"
	"fmt"
)

type TxManager struct {
	DB *sql.DB
}

type TxKey struct {
}

func NewTxManagerInterface(db *sql.DB) *TxManager {
	return &TxManager{DB: db}
}

func (tm *TxManager) DoTransaction(ctx context.Context, callbackFn func(ctx context.Context) error) error {

	tx, errBeginTx := tm.DB.BeginTx(ctx, nil)
	if errBeginTx != nil {
		fmt.Println(errBeginTx, " errror begin tx >> ")
		return errBeginTx
	}

	var errQueryInTransaction error
	defer func() {
		if errQueryInTransaction != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()
	newContext := context.WithValue(ctx, TxKey{}, tx)
	errQueryInTransaction = callbackFn(newContext)
	if errQueryInTransaction != nil {
		fmt.Println(errQueryInTransaction, " errror query transaction >> ")
		return errQueryInTransaction
	}
	return nil
}
