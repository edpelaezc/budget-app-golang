package transactions

import "context"

type ModuleAPI interface {
    CreateTransaction(ctx context.Context, amount float64, description string) error
}
