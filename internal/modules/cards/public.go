package cards

import "context"

type ModuleAPI interface {
    GetCardAvailableCredit(ctx context.Context, cardID string) (float64, error)
}
