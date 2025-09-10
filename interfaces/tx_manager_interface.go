package interfaces

import "context"

type TxManagerInterface interface {
	DoTransaction(ctx context.Context, callbackFn func(ctx context.Context) error) error
}
