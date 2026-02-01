package subscriptions

import "context"

type ModuleAPI interface {
    GetActiveSubscriptions(ctx context.Context) ([]string, error)
}
