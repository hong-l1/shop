package biz

import "context"

// TxManager abstracts a database transaction boundary.
type TxManager interface {
	// WithTx executes fn inside a database transaction.
	// If fn returns an error the transaction is rolled back; otherwise committed.
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
