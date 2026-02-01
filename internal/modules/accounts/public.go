package accounts

import "context"

// ModuleAPI defines the public interface for the Accounts module
type ModuleAPI interface {
    GetAccountBalance(ctx context.Context, accountID string) (float64, error)
}
