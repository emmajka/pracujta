package out

import "context"

// TxProvider runs fn in a transaction. Repos called with the ctx that fn gets
// take part in it. It commits when fn returns nil and rolls back otherwise.
type TxProvider interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
	// InReadTx is for reads that must agree with each other: every statement in
	// fn sees one snapshot, and fn cannot write.
	InReadTx(ctx context.Context, fn func(ctx context.Context) error) error
}
